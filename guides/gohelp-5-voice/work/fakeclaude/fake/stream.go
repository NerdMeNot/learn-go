package fake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

// pair and obj write JSON objects with their keys in the order we wrote them, as the real API does.
type pair struct {
	k string
	v any
}
type obj []pair

func (o obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, p := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(p.k)
		v, err := json.Marshal(p.v)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

var wordRE = regexp.MustCompile(`\S+\s*`)

// chunks splits text into the deltas it will be sent as: a word, with the space after it.
func chunks(text string) []string { return wordRE.FindAllString(text, -1) }

type usage struct {
	in, out, cacheWrite, cacheRead int
}

func (u usage) json(out int) obj {
	return obj{{"input_tokens", u.in}, {"cache_creation_input_tokens", u.cacheWrite}, {"cache_read_input_tokens", u.cacheRead}, {"output_tokens", out}}
}

// estimate makes up token counts, since there is no tokenizer here: about four bytes a token.
// The input count follows the size of the request, so a long conversation costs more.
func estimate(t Turn, bodyLen int, tools []ToolUse) usage {
	outBytes := len(t.Text)
	for _, tu := range tools {
		outBytes += len(tu.Name) + len(tu.Input)
	}
	u := usage{in: (bodyLen + 3) / 4, out: max(1, (outBytes+3)/4)}
	if t.Usage != nil {
		set := func(dst *int, v *int) {
			if v != nil {
				*dst = *v
			}
		}
		set(&u.in, t.Usage.InputTokens)
		set(&u.out, t.Usage.OutputTokens)
		set(&u.cacheWrite, t.Usage.CacheCreationInputTokens)
		set(&u.cacheRead, t.Usage.CacheReadInputTokens)
	}
	return u
}

func (s *Server) gap(t Turn) time.Duration {
	switch {
	case t.GapMs != nil:
		return time.Duration(*t.GapMs) * time.Millisecond
	case s.sc.GapMs != nil:
		return time.Duration(*s.sc.GapMs) * time.Millisecond
	}
	return s.Gap
}

// toolBlocks gives every tool_use an id and an input object.
func toolBlocks(n int, tools []ToolUse) []ToolUse {
	out := make([]ToolUse, len(tools))
	for i, t := range tools {
		if t.ID == "" {
			t.ID = fmt.Sprintf("toolu_fake%02d", i+1)
			if n > 0 {
				t.ID = fmt.Sprintf("toolu_fake%02d_%02d", n, i+1)
			}
		}
		if len(t.Input) == 0 {
			t.Input = json.RawMessage(`{}`)
		}
		out[i] = t
	}
	return out
}

func (s *Server) reply(w http.ResponseWriter, r *http.Request, n int, req Request, body []byte, t Turn) {
	tools := toolBlocks(n, t.Tools)
	stop := t.StopReason
	if stop == "" {
		stop = "end_turn"
		if len(tools) > 0 {
			stop = "tool_use"
		}
	}
	u := estimate(t, len(body), tools)
	id := fmt.Sprintf("msg_fake%06d", n)
	kind := ""
	if t.Fault != nil {
		kind = t.Fault.Kind
	}
	ctx := r.Context()

	if !req.Stream {
		if kind == "malformed_tool" {
			tools = []ToolUse{{ID: "toolu_fake_bad", Name: "read_file", Input: json.RawMessage(`"{\"path\": \"comments_te"`)}}
			stop = "max_tokens"
		}
		if kind == "endless_tool" || kind == "stall" || kind == "cut" || kind == "midstream_error" || kind == "early_error" {
			// Faults of the stream. Without a stream the nearest thing is a reply that never comes.
			s.say("#%d -> %s on a blocking request: holding the reply back", n, kind)
			pause(ctx, time.Duration(max(t.Fault.ForMs, 1000))*time.Millisecond)
			return
		}
		pieces := chunks(t.Text)
		total := time.Duration(len(pieces)) * s.gap(t)
		if kind == "slow" {
			total = time.Duration(t.Fault.Seconds * float64(time.Second))
		}
		if !pause(ctx, total) {
			s.say("#%d client went away before the reply was ready", n)
			return
		}
		content := []any{}
		if t.Text != "" {
			content = append(content, obj{{"type", "text"}, {"text", t.Text}})
		}
		for _, tu := range tools {
			var in any = tu.Input
			content = append(content, obj{{"type", "tool_use"}, {"id", tu.ID}, {"name", tu.Name}, {"input", in}})
		}
		s.say("#%d -> 200 (blocking, stop_reason %s)", n, stop)
		w.Header().Set("content-type", "application/json")
		w.Header().Set("request-id", requestID(n))
		json.NewEncoder(w).Encode(obj{
			{"id", id}, {"type", "message"}, {"role", "assistant"}, {"content", content},
			{"model", req.Model}, {"stop_reason", stop}, {"stop_sequence", nil}, {"usage", u.json(u.out)},
		})
		return
	}
	s.stream(w, r, n, req, t, tools, stop, u, id)
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request, n int, req Request, t Turn, tools []ToolUse, stop string, u usage, id string) {
	ctx := r.Context()
	rc := http.NewResponseController(w)
	flush := func() { rc.Flush() }
	event := func(name string, data any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
		flush()
	}
	gone := func() {
		s.say("#%d client went away before the stream finished", n)
	}
	overloaded := func() {
		event("error", obj{{"type", "error"}, {"error", obj{{"type", "overloaded_error"}, {"message", "Overloaded"}}}})
	}
	kind, after := "", 0
	var fault Fault
	if t.Fault != nil {
		fault = *t.Fault
		kind, after = fault.Kind, fault.AfterChunks
	}
	w.Header().Set("content-type", "text/event-stream")
	w.Header().Set("cache-control", "no-cache")
	w.Header().Set("request-id", requestID(n))
	w.WriteHeader(200)
	flush()

	if kind == "early_error" {
		s.say("#%d -> 200, then an overloaded_error event before any text", n)
		overloaded()
		return
	}

	event("message_start", obj{{"type", "message_start"}, {"message", obj{
		{"id", id}, {"type", "message"}, {"role", "assistant"}, {"content", []any{}},
		{"model", req.Model}, {"stop_reason", nil}, {"stop_sequence", nil}, {"usage", u.json(1)}}}})
	event("ping", obj{{"type", "ping"}})

	index := 0
	pieces := chunks(t.Text)
	gap := s.gap(t)
	if kind == "slow" && len(pieces) > 0 {
		gap = time.Duration(fault.Seconds * float64(time.Second) / float64(len(pieces)))
	}
	if len(pieces) > 0 {
		event("content_block_start", obj{{"type", "content_block_start"}, {"index", index}, {"content_block", obj{{"type", "text"}, {"text", ""}}}})
		for i, p := range pieces {
			if !pause(ctx, gap) {
				gone()
				return
			}
			event("content_block_delta", obj{{"type", "content_block_delta"}, {"index", index}, {"delta", obj{{"type", "text_delta"}, {"text", p}}}})
			if i+1 == after {
				switch kind {
				case "midstream_error":
					s.say("#%d -> 200, then an overloaded_error event after %d chunks", n, after)
					overloaded()
					return
				case "cut":
					s.say("#%d -> 200, %d chunks, then the connection was closed", n, after)
					panic(http.ErrAbortHandler)
				case "stall":
					s.say("#%d -> 200, %d chunks, then silence for %dms", n, after, fault.ForMs)
					if !pause(ctx, time.Duration(fault.ForMs)*time.Millisecond) {
						s.say("#%d client gave up on the silent stream", n)
					}
					return
				}
			}
			if i%10 == 9 {
				event("ping", obj{{"type", "ping"}})
			}
		}
		event("content_block_stop", obj{{"type", "content_block_stop"}, {"index", index}})
		index++
	}

	if kind == "malformed_tool" {
		stop = "max_tokens"
		tools = []ToolUse{{ID: "toolu_fake_bad", Name: "read_file", Input: json.RawMessage(`{"path": "comments_te`)}}
	}
	for _, tu := range tools {
		event("content_block_start", obj{{"type", "content_block_start"}, {"index", index}, {"content_block", obj{{"type", "tool_use"}, {"id", tu.ID}, {"name", tu.Name}, {"input", obj{}}}}})
		if kind == "endless_tool" {
			s.say("#%d -> 200, a tool_use that never stops arriving", n)
			event("content_block_delta", obj{{"type", "content_block_delta"}, {"index", index}, {"delta", obj{{"type", "input_json_delta"}, {"partial_json", `{"command": "`}}}})
			limit := time.Duration(fault.ForMs) * time.Millisecond
			if limit == 0 {
				limit = 10 * time.Minute
			}
			deadline := time.Now().Add(limit)
			for time.Now().Before(deadline) {
				if !pause(ctx, 100*time.Millisecond) {
					gone()
					return
				}
				event("content_block_delta", obj{{"type", "content_block_delta"}, {"index", index}, {"delta", obj{{"type", "input_json_delta"}, {"partial_json", "echo "}}}})
			}
			return
		}
		// The input arrives in a few pieces, as the real API sends it, to be joined and parsed at the end.
		for _, part := range splitJSON(string(tu.Input)) {
			event("content_block_delta", obj{{"type", "content_block_delta"}, {"index", index}, {"delta", obj{{"type", "input_json_delta"}, {"partial_json", part}}}})
		}
		event("content_block_stop", obj{{"type", "content_block_stop"}, {"index", index}})
		index++
	}
	event("message_delta", obj{{"type", "message_delta"}, {"delta", obj{{"stop_reason", stop}, {"stop_sequence", nil}}}, {"usage", u.json(u.out)}})
	event("message_stop", obj{{"type", "message_stop"}})
	s.say("#%d -> 200 (stream finished, stop_reason %s)", n, stop)
}

// splitJSON cuts a JSON text into a few pieces at arbitrary places: a client that assumes each
// piece is parseable on its own is wrong, and this is how it finds out.
func splitJSON(s string) []string {
	if len(s) <= 6 {
		return []string{s}
	}
	var parts []string
	for len(s) > 0 {
		k := min(len(s), 9)
		// do not cut a multi-byte character in half
		for k < len(s) && k > 0 && s[k]&0xC0 == 0x80 {
			k++
		}
		parts = append(parts, s[:k])
		s = s[k:]
	}
	return parts
}

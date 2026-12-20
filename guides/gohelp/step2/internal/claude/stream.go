package claude

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"gohelp/internal/sse"
)

// usagePatch is a usage object in which only some numbers may be present. message_start has all
// four; message_delta has the ones that changed, as running totals: they replace, not add.
type usagePatch struct {
	InputTokens              *int `json:"input_tokens"`
	OutputTokens             *int `json:"output_tokens"`
	CacheCreationInputTokens *int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     *int `json:"cache_read_input_tokens"`
}

func (p usagePatch) apply(u *Usage) {
	if p.InputTokens != nil {
		u.InputTokens = *p.InputTokens
	}
	if p.OutputTokens != nil {
		u.OutputTokens = *p.OutputTokens
	}
	if p.CacheCreationInputTokens != nil {
		u.CacheCreationInputTokens = *p.CacheCreationInputTokens
	}
	if p.CacheReadInputTokens != nil {
		u.CacheReadInputTokens = *p.CacheReadInputTokens
	}
}

// readStream turns the server-sent events of a streamed reply into resp. quiet, if not nil, is the
// idle watchdog: it is restarted for every event, pings included. onText gets each text delta.
//
// When it returns an error, resp holds what arrived: text so far, and the usage reported so far.
// A tool_use that had not finished arriving is left out, because half a tool call is not a tool call.
func readStream(r io.Reader, resp *Response, quiet *time.Timer, idle time.Duration, onText func(string)) error {
	type slot struct {
		json strings.Builder // tool_use input arrives as fragments of one JSON text
		done bool
	}
	var slots []*slot
	finish := func() { // leave resp.Content with only the blocks that are whole
		var keep []Block
		for i, b := range resp.Content {
			if b.Type == TypeToolUse && !slots[i].done {
				continue
			}
			keep = append(keep, b)
		}
		resp.Content = keep
	}
	sawStop := false

	err := sse.Read(r, func(ev sse.Event) error {
		if quiet != nil {
			quiet.Reset(idle)
		}
		switch ev.Name {
		case "message_start":
			var m struct {
				Message struct {
					ID    string     `json:"id"`
					Model string     `json:"model"`
					Usage usagePatch `json:"usage"`
				} `json:"message"`
			}
			if err := json.Unmarshal([]byte(ev.Data), &m); err != nil {
				return fmt.Errorf("bad message_start: %w", err)
			}
			resp.ID, resp.Model = m.Message.ID, m.Message.Model
			m.Message.Usage.apply(&resp.Usage)

		case "content_block_start":
			var s struct {
				Index        int             `json:"index"`
				ContentBlock json.RawMessage `json:"content_block"`
			}
			if err := json.Unmarshal([]byte(ev.Data), &s); err != nil {
				return fmt.Errorf("bad content_block_start: %w", err)
			}
			if s.Index != len(resp.Content) {
				return fmt.Errorf("content_block_start for block %d, expected %d", s.Index, len(resp.Content))
			}
			var b Block
			if err := json.Unmarshal(s.ContentBlock, &b); err != nil {
				return fmt.Errorf("bad content block: %w", err)
			}
			b.Input = nil // the start event carries a placeholder {}; the real input arrives as deltas
			resp.Content = append(resp.Content, b)
			slots = append(slots, &slot{done: b.Type != TypeToolUse})

		case "content_block_delta":
			var d struct {
				Index int `json:"index"`
				Delta struct {
					Type        string `json:"type"`
					Text        string `json:"text"`
					PartialJSON string `json:"partial_json"`
				} `json:"delta"`
			}
			if err := json.Unmarshal([]byte(ev.Data), &d); err != nil {
				return fmt.Errorf("bad content_block_delta: %w", err)
			}
			if d.Index < 0 || d.Index >= len(resp.Content) {
				return fmt.Errorf("delta for block %d, which has not started", d.Index)
			}
			switch d.Delta.Type {
			case "text_delta":
				resp.Content[d.Index].Text += d.Delta.Text
				if d.Delta.Text != "" {
					onText(d.Delta.Text)
				}
			case "input_json_delta":
				slots[d.Index].json.WriteString(d.Delta.PartialJSON)
			}
			// Other delta types (thinking, citations, ...) are ignored: this client does not turn them on.

		case "content_block_stop":
			var s struct {
				Index int `json:"index"`
			}
			if err := json.Unmarshal([]byte(ev.Data), &s); err != nil || s.Index < 0 || s.Index >= len(resp.Content) {
				return fmt.Errorf("bad content_block_stop: %s", ev.Data)
			}
			b := &resp.Content[s.Index]
			if b.Type == TypeToolUse {
				text := strings.TrimSpace(slots[s.Index].json.String())
				if text == "" {
					text = "{}" // a tool with no arguments sends no fragments
				}
				if !isObject(json.RawMessage(text)) {
					return fmt.Errorf("%w: tool %q, input so far %q", ErrMalformedToolCall, b.Name, text)
				}
				b.Input = json.RawMessage(text)
			}
			slots[s.Index].done = true

		case "message_delta":
			var m struct {
				Delta struct {
					StopReason string `json:"stop_reason"`
				} `json:"delta"`
				Usage usagePatch `json:"usage"`
			}
			if err := json.Unmarshal([]byte(ev.Data), &m); err != nil {
				return fmt.Errorf("bad message_delta: %w", err)
			}
			if m.Delta.StopReason != "" {
				resp.StopReason = m.Delta.StopReason
			}
			m.Usage.apply(&resp.Usage) // cumulative: replaces what message_start said

		case "message_stop":
			sawStop = true

		case "error":
			// The status line said 200 long ago; this is where the bad news arrives.
			e := errorFromEvent(ev.Data)
			e.RequestID = resp.RequestID
			return e
		}
		return nil
	})
	finish()
	if err != nil {
		return err
	}
	if !sawStop {
		return ErrIncomplete
	}
	return nil
}

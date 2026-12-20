package fake

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Version is the anthropic-version the server is written against. A request without
// the header is refused, as the real API refuses it; the value is not compared.
const Version = "2026-10-21"

// Server is the stand-in. Use New, then serve it with http.Serve or httptest.NewServer.
type Server struct {
	// Gap is the default pause between two text deltas (a Scenario or Turn can override it).
	Gap time.Duration
	// Logf, if set, receives every log line as well as Log() keeping it.
	Logf func(format string, args ...any)
	// RecordDir, if set, gets every Messages request saved as N.json (pretty-printed).
	RecordDir string

	mu        sync.Mutex
	sc        Scenario
	n         int // Messages requests seen
	turnsUsed int // turns of the scenario played so far
	reqs      []Recorded
	lines     []string
	throttle  struct { // an enforced retry-after window
		at     time.Time
		window time.Duration
		on     bool
	}
	things int
	keys   map[string]int
}

// Recorded is one request the server received.
type Recorded struct {
	N      int
	Header http.Header
	Body   []byte
	Status int // what the server answered with (200 for a stream, even one that failed later)
}

// Request is the part of a recorded body that tests usually look at.
type Request struct {
	Model     string            `json:"model"`
	MaxTokens int               `json:"max_tokens"`
	Stream    bool              `json:"stream"`
	System    json.RawMessage   `json:"system"`
	Messages  []Message         `json:"messages"`
	Tools     []json.RawMessage `json:"tools"`
}

// Message is one message of the conversation as sent.
type Message struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// Parsed decodes the body of a recorded request.
func (r Recorded) Parsed() (Request, error) {
	var q Request
	err := json.Unmarshal(r.Body, &q)
	return q, err
}

// ToolNames lists the names of the tools a request offered.
func (q Request) ToolNames() []string {
	var names []string
	for _, t := range q.Tools {
		var n struct {
			Name string `json:"name"`
		}
		json.Unmarshal(t, &n)
		names = append(names, n.Name)
	}
	return names
}

// New makes a server that plays the scenario.
func New(sc Scenario) *Server {
	return &Server{sc: sc, keys: map[string]int{}}
}

// Requests returns every Messages request received so far.
func (s *Server) Requests() []Recorded {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Recorded(nil), s.reqs...)
}

// Log returns the log lines so far.
func (s *Server) Log() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.lines...)
}

func (s *Server) say(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	s.mu.Lock()
	s.lines = append(s.lines, line)
	logf := s.Logf
	s.mu.Unlock()
	if logf != nil {
		logf("%s", line)
	}
}

// ServeHTTP makes Server an http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "POST" && r.URL.Path == "/v1/messages":
		s.messages(w, r)
	case r.Method == "POST" && r.URL.Path == "/v1/things":
		s.createThing(w, r)
	default:
		s.fail(w, 0, 404, "not_found_error", "fakeclaude only has POST /v1/messages", nil)
	}
}

// ---- errors

type errBody struct {
	Type      string `json:"type"`
	Error     errObj `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}
type errObj struct {
	Type    string      `json:"type"`
	Message string      `json:"message"`
	Details *errDetails `json:"details,omitempty"`
}
type errDetails struct {
	ErrorCode string `json:"error_code"`
}

func requestID(n int) string { return fmt.Sprintf("req_fake%06d", n) }

func (s *Server) fail(w http.ResponseWriter, n, status int, typ, msg string, details *errDetails) {
	w.Header().Set("content-type", "application/json")
	w.Header().Set("request-id", requestID(n))
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errBody{"error", errObj{typ, msg, details}, requestID(n)})
}

// ---- one Messages request

func (s *Server) messages(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req Request
	json.Unmarshal(body, &req)

	s.mu.Lock()
	s.n++
	n := s.n
	rec := Recorded{N: n, Header: r.Header.Clone(), Body: body, Status: 200}
	s.reqs = append(s.reqs, rec)
	s.mu.Unlock()
	status := func(code int) {
		s.mu.Lock()
		s.reqs[n-1].Status = code
		s.mu.Unlock()
	}
	refuse := func(code int, typ, msg string) {
		status(code)
		s.say("#%d -> %d %s: %s", n, code, typ, msg)
		s.fail(w, n, code, typ, msg, nil)
	}
	s.save(n, body)

	if n == 1 {
		s.say("#1 headers: anthropic-version=%s content-type=%s auth=%s", r.Header.Get("anthropic-version"), r.Header.Get("content-type"), authScheme(r))
	}
	if authScheme(r) == "none" {
		refuse(401, "authentication_error", "(fakeclaude) no credential: send Authorization: Bearer <key> or x-api-key")
		return
	}
	if r.Header.Get("anthropic-version") == "" || req.MaxTokens < 1 || req.Model == "" {
		refuse(400, "invalid_request_error", "anthropic-version, model and max_tokens are required")
		return
	}
	var extra map[string]json.RawMessage
	json.Unmarshal(body, &extra)
	for _, k := range []string{"temperature", "top_p", "top_k"} {
		if _, ok := extra[k]; ok {
			refuse(400, "invalid_request_error", k+": no longer accepted since API version 2026-10-21")
			return
		}
	}
	if msg := checkMessages(req.Messages); msg != "" {
		refuse(400, "invalid_request_error", msg)
		return
	}

	turn, early, ok := s.pick(n)
	if early != nil {
		status(429)
		s.say("#%d -> 429 rate_limit_error, retry-after %ds (refused again: inside the window)", n, early.RetryAfter)
		w.Header().Set("retry-after", strconv.Itoa(early.RetryAfter))
		s.fail(w, n, 429, "rate_limit_error", "(fakeclaude) still inside the retry-after window", nil)
		return
	}
	if !ok {
		refuse(500, "api_error", "(fakeclaude) the scenario has run out of turns; add one or set repeat_last")
		return
	}
	if msg := checkExpect(turn.Expect, req); msg != "" {
		refuse(400, "invalid_request_error", "(fakeclaude) expectation failed: "+msg)
		return
	}

	ctx := r.Context()
	f := turn.Fault
	if f != nil {
		if s.failWith(w, n, *f, status) {
			return
		}
		if f.Kind == "slow_headers" {
			s.say("#%d holding the headers back for %dms", n, f.ForMs)
			if !pause(ctx, time.Duration(f.ForMs)*time.Millisecond) {
				s.say("#%d client went away before the headers were sent", n)
				return
			}
		}
		if f.Kind == "lose" {
			s.say("#%d -> closing the connection without answering", n)
			status(0)
			panic(http.ErrAbortHandler)
		}
	}
	s.reply(w, r, n, req, body, turn)
}

// pick chooses the turn for request n. early is non-nil when the request arrived inside an
// enforced retry-after window and must be refused again without using up a turn.
func (s *Server) pick(n int) (t Turn, early *Fault, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.throttle.on {
		left := s.throttle.window - time.Since(s.throttle.at)
		if left > 0 {
			return t, &Fault{RetryAfter: int((left + time.Second - 1) / time.Second)}, true
		}
		s.throttle.on = false
	}
	idx := s.turnsUsed
	switch {
	case idx < len(s.sc.Turns):
		t = s.sc.Turns[idx]
	case s.sc.RepeatLast && len(s.sc.Turns) > 0:
		t = s.sc.Turns[len(s.sc.Turns)-1]
	default:
		return t, nil, false
	}
	s.turnsUsed++
	return t, nil, true
}

func authScheme(r *http.Request) string {
	switch {
	case strings.TrimPrefix(r.Header.Get("authorization"), "Bearer ") != "":
		return "bearer"
	case r.Header.Get("x-api-key") != "":
		return "x-api-key"
	}
	return "none"
}

// failWith answers with an error status when the fault is one of those. It reports whether it did.
func (s *Server) failWith(w http.ResponseWriter, n int, f Fault, status func(int)) bool {
	code, typ, msg := 0, "", ""
	var details *errDetails
	switch f.Kind {
	case "rate_limit":
		s.mu.Lock()
		s.throttle.at, s.throttle.window, s.throttle.on = time.Now(), time.Duration(f.RetryAfter)*time.Second, f.Enforce
		s.mu.Unlock()
		w.Header().Set("retry-after", strconv.Itoa(f.RetryAfter))
		code, typ, msg = 429, "rate_limit_error", "(fakeclaude) rate limit reached"
	case "overloaded":
		code, typ, msg = 529, "overloaded_error", "Overloaded"
	case "server_error":
		if f.ShouldRetry != nil {
			w.Header().Set("x-should-retry", strconv.FormatBool(*f.ShouldRetry))
		}
		code, typ, msg = 500, "api_error", "(fakeclaude) internal error"
	case "spend_limit":
		code, typ, msg = 429, "rate_limit_error", "(fakeclaude) you have reached your API usage limits"
		details = &errDetails{"enforced_spend_limit_reached"}
	case "http":
		code, typ, msg = f.Status, f.Type, f.Message
		if msg == "" {
			msg = "(fakeclaude) " + http.StatusText(code)
		}
	default:
		return false
	}
	status(code)
	extra := ""
	if f.Kind == "rate_limit" {
		extra = fmt.Sprintf(", retry-after %ds", f.RetryAfter)
	}
	s.say("#%d -> %d %s%s", n, code, typ, extra)
	s.fail(w, n, code, typ, msg, details)
	return true
}

// checkMessages applies the rules the real API applies to tool_use and tool_result blocks:
// every tool_use must be answered in the very next message, by a user message that starts with
// the tool_result blocks, and a tool_result must answer a tool_use that came just before.
func checkMessages(msgs []Message) string {
	type block struct {
		Type      string `json:"type"`
		ID        string `json:"id"`
		ToolUseID string `json:"tool_use_id"`
	}
	blocks := func(m Message) []block {
		var bs []block
		json.Unmarshal(m.Content, &bs) // a string content leaves bs empty
		return bs
	}
	if len(msgs) == 0 {
		return "messages: at least one message is required"
	}
	for i, m := range msgs {
		if m.Role != "user" && m.Role != "assistant" {
			return fmt.Sprintf("messages.%d.role: must be user or assistant", i)
		}
		bs := blocks(m)
		var uses []string
		for _, b := range bs {
			if b.Type == "tool_use" {
				if m.Role != "assistant" {
					return fmt.Sprintf("messages.%d: tool_use blocks are only allowed in assistant messages", i)
				}
				uses = append(uses, b.ID)
			}
		}
		if len(uses) > 0 {
			if i+1 >= len(msgs) {
				return fmt.Sprintf("messages.%d: `tool_use` ids were found without `tool_result` blocks immediately after: %s. Each `tool_use` block must have a corresponding `tool_result` block in the next message.", i, strings.Join(uses, ", "))
			}
			next := msgs[i+1]
			nb := blocks(next)
			answered := map[string]bool{}
			seenOther := false
			for _, b := range nb {
				if b.Type == "tool_result" {
					if seenOther {
						return fmt.Sprintf("messages.%d: `tool_result` blocks must come before any other content in the message", i+1)
					}
					answered[b.ToolUseID] = true
				} else {
					seenOther = true
				}
			}
			var missing []string
			for _, id := range uses {
				if !answered[id] {
					missing = append(missing, id)
				}
			}
			if next.Role != "user" || len(missing) > 0 {
				if len(missing) == 0 {
					missing = uses
				}
				return fmt.Sprintf("messages.%d: `tool_use` ids were found without `tool_result` blocks immediately after: %s. Each `tool_use` block must have a corresponding `tool_result` block in the next message.", i, strings.Join(missing, ", "))
			}
		}
		if m.Role == "user" {
			for _, b := range bs {
				if b.Type != "tool_result" {
					continue
				}
				ok := false
				if i > 0 {
					for _, p := range blocks(msgs[i-1]) {
						if p.Type == "tool_use" && p.ID == b.ToolUseID {
							ok = true
						}
					}
				}
				if !ok {
					return fmt.Sprintf("messages.%d: unexpected `tool_use_id` found in `tool_result` blocks: %s. Each `tool_result` block must have a corresponding `tool_use` block in the previous message.", i, b.ToolUseID)
				}
			}
		}
	}
	if msgs[len(msgs)-1].Role != "user" {
		return "messages: the last message must be from the user (this stand-in does not support prefill)"
	}
	return ""
}

func checkExpect(e *Expect, req Request) string {
	if e == nil {
		return ""
	}
	if e.Messages != nil && len(req.Messages) != *e.Messages {
		return fmt.Sprintf("want %d messages, got %d", *e.Messages, len(req.Messages))
	}
	if e.LastMessageContains != "" {
		last := ""
		if len(req.Messages) > 0 {
			last = string(req.Messages[len(req.Messages)-1].Content)
		}
		// Content is JSON text: compare against the decoded form too, so that quotes and newlines match.
		var decoded string
		if b, err := json.Marshal(json.RawMessage(last)); err == nil {
			decoded = string(b)
		}
		if !strings.Contains(last, e.LastMessageContains) && !strings.Contains(unescape(last), e.LastMessageContains) && !strings.Contains(decoded, e.LastMessageContains) {
			return fmt.Sprintf("the last message does not contain %q", e.LastMessageContains)
		}
	}
	have := map[string]bool{}
	for _, n := range req.ToolNames() {
		have[n] = true
	}
	for _, want := range e.ToolsOffered {
		if !have[want] {
			return fmt.Sprintf("the request did not offer a tool called %q", want)
		}
	}
	return ""
}

// unescape turns JSON string escapes back into characters, crudely, for substring checks.
func unescape(s string) string {
	var v any
	if json.Unmarshal([]byte(s), &v) != nil {
		return s
	}
	var b strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			b.WriteString(x)
			b.WriteByte('\n')
		case []any:
			for _, e := range x {
				walk(e)
			}
		case map[string]any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	return b.String()
}

func (s *Server) save(n int, body []byte) {
	if s.RecordDir == "" {
		return
	}
	os.MkdirAll(s.RecordDir, 0o755)
	var pretty bytes.Buffer
	if json.Indent(&pretty, body, "", "  ") != nil {
		pretty.Reset()
		pretty.Write(body)
	}
	pretty.WriteByte('\n')
	os.WriteFile(filepath.Join(s.RecordDir, fmt.Sprintf("%d.json", n)), pretty.Bytes(), 0o644)
	var req Request
	json.Unmarshal(body, &req)
	f, err := os.OpenFile(filepath.Join(s.RecordDir, "log.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		fmt.Fprintf(f, "request %d: %2d messages %9d bytes\n", n, len(req.Messages), len(body))
		f.Close()
	}
}

// pause waits d, or returns false as soon as ctx ends.
func pause(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// ---- the toy endpoint

// Things is how many things POST /v1/things has created so far.
func (s *Server) Things() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.things
}

// createThing is not part of Anthropic's API. It is here to show what retrying a POST that
// creates something can do, and what an Idempotency-Key header is for. Script it with
// fakeclaude's "lose" step: it creates the thing and then closes the connection.
func (s *Server) createThing(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	key := r.Header.Get("Idempotency-Key")
	s.mu.Lock()
	id, seen := s.keys[key]
	if key != "" && seen {
		s.mu.Unlock()
		s.say("key %q seen before: replaying thing_%d, creating nothing", key, id)
		fmt.Fprintf(w, `{"id":"thing_%d"}`+"\n", id)
		return
	}
	s.things++
	id = s.things
	if key != "" {
		s.keys[key] = id
	}
	lose := false
	if s.turnsUsed < len(s.sc.Turns) {
		t := s.sc.Turns[s.turnsUsed]
		s.turnsUsed++
		lose = t.Fault != nil && t.Fault.Kind == "lose"
	}
	s.mu.Unlock()
	s.say("created thing_%d", id)
	if lose {
		s.say("...and closed the connection without answering")
		panic(http.ErrAbortHandler)
	}
	fmt.Fprintf(w, `{"id":"thing_%d"}`+"\n", id)
}

package claude

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"fakeclaude/fake"
)

// rig is a client wired to an in-process fakeclaude that plays the scenario.
type rig struct {
	*Client
	srv    *fake.Server
	waits  []time.Duration // what the client would have slept, in order
	events []RetryEvent
	mu     sync.Mutex
}

func newRig(t *testing.T, turns ...fake.Turn) *rig {
	t.Helper()
	return newRigFor(t, fake.Scenario{Turns: turns})
}

func newRigFor(t *testing.T, sc fake.Scenario) *rig {
	t.Helper()
	srv := fake.New(sc)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	r := &rig{Client: New(ts.URL, "test-key"), srv: srv}
	r.Retry.Sleep = func(ctx context.Context, d time.Duration) error { // no real waiting in tests
		r.mu.Lock()
		r.waits = append(r.waits, d)
		r.mu.Unlock()
		return ctx.Err()
	}
	r.Retry.Jitter = func(ceiling time.Duration) time.Duration { return ceiling } // the worst case, deterministic
	r.OnRetry = func(e RetryEvent) { r.events = append(r.events, e) }
	return r
}

func ask(q string) Request { return Request{Messages: []Message{User(q)}} }

func TestStreamDeliversTextAsItArrives(t *testing.T) {
	r := newRig(t, fake.Say("one two three four five"))
	var deltas []string
	resp, err := r.Stream(context.Background(), ask("count"), func(s string) { deltas = append(deltas, s) })
	if err != nil {
		t.Fatal(err)
	}
	if len(deltas) != 5 || strings.Join(deltas, "") != "one two three four five" {
		t.Errorf("deltas = %q, want five pieces that join to the text", deltas)
	}
	if resp.Text() != "one two three four five" || resp.StopReason != "end_turn" {
		t.Errorf("resp = %q / %s", resp.Text(), resp.StopReason)
	}
	// message_start says output_tokens=1 (a placeholder); message_delta's running total must win.
	if resp.Usage.OutputTokens <= 1 || resp.Usage.InputTokens == 0 {
		t.Errorf("usage = %+v: the output count must come from message_delta", resp.Usage)
	}
	if resp.RequestID == "" {
		t.Error("no request id kept")
	}
}

func TestRequestShape(t *testing.T) {
	r := newRig(t, fake.Say("ok"))
	r.Model = "claude-sonnet-5-5"
	if _, err := r.Complete(context.Background(), Request{System: "be brief", Messages: []Message{User("hi")}}); err != nil {
		t.Fatal(err)
	}
	rec := r.srv.Requests()[0]
	if got := rec.Header.Get("authorization"); got != "Bearer test-key" {
		t.Errorf("authorization = %q", got)
	}
	if rec.Header.Get("anthropic-version") != Version {
		t.Errorf("anthropic-version = %q", rec.Header.Get("anthropic-version"))
	}
	var m map[string]json.RawMessage
	json.Unmarshal(rec.Body, &m)
	for _, banned := range []string{"temperature", "top_p", "top_k", "tools"} {
		if _, ok := m[banned]; ok {
			t.Errorf("body has %q: removed in 2026-10-21 (or empty and so left out)", banned)
		}
	}
	if string(m["stream"]) != "false" || string(m["system"]) != `"be brief"` {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestCompleteBlocking(t *testing.T) {
	r := newRig(t, fake.Say("a whole answer"))
	resp, err := r.Complete(context.Background(), ask("hi"))
	if err != nil || resp.Text() != "a whole answer" {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
}

func TestToolUseIsAssembledFromFragments(t *testing.T) {
	r := newRig(t, fake.Use("Let me look.", fake.Tool("read_file", map[string]string{"path": "comments_test.go"})))
	req := Request{Messages: []Message{User("why does my test fail?")}, Tools: []ToolDef{{
		Name: "read_file", Description: "read a file",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
	}}}
	resp, err := r.Stream(context.Background(), req, nil)
	if err != nil {
		t.Fatal(err)
	}
	uses := resp.ToolUses()
	if resp.StopReason != "tool_use" || len(uses) != 1 {
		t.Fatalf("stop=%s uses=%d", resp.StopReason, len(uses))
	}
	if uses[0].Name != "read_file" || string(uses[0].Input) != `{"path":"comments_test.go"}` || uses[0].ID == "" {
		t.Errorf("tool use = %+v", uses[0])
	}
	if resp.Text() != "Let me look." {
		t.Errorf("text = %q", resp.Text())
	}

	// The whole conversation round trips: assistant turn back unchanged, then the result. The fake
	// refuses a history where a tool_use is not answered at once, as the real API does.
	history := append(req.Messages, resp.Message(), UserBlocks(ToolResult(uses[0].ID, "package blog", false)))
	r2 := newRig(t, fake.Say("It wants 1 comment."))
	req.Messages = history
	if _, err := r2.Stream(context.Background(), req, nil); err != nil {
		t.Fatalf("a correct history was refused: %v", err)
	}
	if got := r2.srv.Requests()[0].Body; !strings.Contains(string(got), `"tool_use_id":"`+uses[0].ID+`"`) || !strings.Contains(string(got), `"name":"read_file"`) {
		t.Errorf("history on the wire: %s", got)
	}
}

func TestToolUseWithoutResultIsRefusedByTheAPI(t *testing.T) {
	r := newRig(t, fake.Say("never reached"))
	req := Request{Messages: []Message{User("q"), Assistant(Block{Type: TypeToolUse, ID: "toolu_1", Name: "read_file"}), User("next question")}}
	_, err := r.Stream(context.Background(), req, nil)
	var api *APIError
	if !errors.As(err, &api) || api.Status != 400 || !strings.Contains(api.Message, "tool_use") {
		t.Fatalf("err = %v, want the 400 about tool_use ids without tool_result", err)
	}
	if n := len(r.srv.Requests()); n != 1 {
		t.Errorf("a 400 was retried: %d requests", n)
	}
}

func TestUnknownBlocksSurviveARoundTrip(t *testing.T) {
	in := `{"type":"thinking","thinking":"hm","signature":"abc"}`
	var b Block
	if err := json.Unmarshal([]byte(in), &b); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(b)
	if err != nil || string(out) != in {
		t.Errorf("out=%s err=%v, want the bytes back unchanged", out, err)
	}
	empty, _ := json.Marshal(Block{Type: TypeToolUse, ID: "x", Name: "n"})
	if !strings.Contains(string(empty), `"input":{}`) {
		t.Errorf("a tool_use with no input must still carry {}: %s", empty)
	}
	if _, err := json.Marshal(Block{Type: "bogus"}); err == nil {
		t.Error("wrote a block of a type it does not know how to write")
	}
}

// ---- the status line lies about streams

func TestErrorEventAfterTextIsAnErrorAndIsNotRetried(t *testing.T) {
	r := newRig(t, fake.Say("The status said 200 and then this happens").With(fake.Fault{Kind: "midstream_error", AfterChunks: 3}), fake.Say("never asked for"))
	var shown strings.Builder
	resp, err := r.Stream(context.Background(), ask("q"), func(s string) { shown.WriteString(s) })
	var api *APIError
	if !errors.As(err, &api) || api.Type != "overloaded_error" || api.Status != 0 {
		t.Fatalf("err = %v, want an overloaded_error that arrived as an event", err)
	}
	if !strings.Contains(err.Error(), "not retried") || len(r.srv.Requests()) != 1 {
		t.Errorf("err=%v requests=%d: text was on the screen, so asking again would print it twice", err, len(r.srv.Requests()))
	}
	if resp.Text() != shown.String() || shown.String() == "" {
		t.Errorf("partial response %q vs shown %q", resp.Text(), shown.String())
	}
	if resp.Usage.InputTokens == 0 || resp.Usage.OutputTokens != 1 {
		t.Errorf("partial usage = %+v: input is known from message_start, output is only the placeholder", resp.Usage)
	}
}

func TestErrorEventBeforeAnyTextIsRetried(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "early_error"}), fake.Say("second try"))
	resp, err := r.Stream(context.Background(), ask("q"), nil)
	if err != nil || resp.Text() != "second try" {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	if len(r.srv.Requests()) != 2 || len(r.events) != 1 {
		t.Errorf("requests=%d events=%d", len(r.srv.Requests()), len(r.events))
	}
}

func TestConnectionCutMidSentence(t *testing.T) {
	r := newRig(t, fake.Say("a sentence that is cut in the middle by a closed connection").With(fake.Fault{Kind: "cut", AfterChunks: 3}))
	resp, err := r.Stream(context.Background(), ask("q"), nil)
	if err == nil {
		t.Fatal("a cut stream was reported as success")
	}
	if len(r.srv.Requests()) != 1 || !strings.Contains(err.Error(), "not retried") {
		t.Errorf("requests=%d err=%v", len(r.srv.Requests()), err)
	}
	if resp.Text() == "" {
		t.Error("the text that did arrive was lost")
	}
}

// ---- retries

func TestRetryAfterIsHonoured(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "rate_limit", RetryAfter: 2}), fake.Say("fine"))
	if _, err := r.Stream(context.Background(), ask("q"), nil); err != nil {
		t.Fatal(err)
	}
	if len(r.waits) != 1 || r.waits[0] != 2*time.Second {
		t.Errorf("waits = %v, want exactly the 2s retry-after said", r.waits)
	}
}

func TestBackoffWithoutRetryAfterDoublesUpToTheCeiling(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "overloaded"}), fake.Fail(fake.Fault{Kind: "overloaded"}), fake.Fail(fake.Fault{Kind: "overloaded"}), fake.Say("fine"))
	r.Retry.MaxAttempts = 4
	if _, err := r.Stream(context.Background(), ask("q"), nil); err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second} // Jitter is set to return the ceiling
	if len(r.waits) != 3 || r.waits[0] != want[0] || r.waits[1] != want[1] || r.waits[2] != want[2] {
		t.Errorf("waits = %v, want %v", r.waits, want)
	}
}

func TestGivesUpAfterMaxAttempts(t *testing.T) {
	r := newRigFor(t, fake.Scenario{Turns: []fake.Turn{fake.Fail(fake.Fault{Kind: "overloaded"})}, RepeatLast: true})
	r.Retry.MaxAttempts = 3
	_, err := r.Stream(context.Background(), ask("q"), nil)
	if err == nil || !strings.Contains(err.Error(), "after 3 attempts") || len(r.srv.Requests()) != 3 {
		t.Errorf("err=%v requests=%d", err, len(r.srv.Requests()))
	}
}

func TestWhatIsNotRetried(t *testing.T) {
	no := false
	cases := map[string]fake.Fault{
		"spend limit (a 429 that waiting will not fix)": {Kind: "spend_limit"},
		"x-should-retry: false":                         {Kind: "server_error", ShouldRetry: &no},
		"400":                                           {Kind: "http", Status: 400, Type: "invalid_request_error", Message: "bad"},
		"401":                                           {Kind: "http", Status: 401, Type: "authentication_error", Message: "no"},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, fake.Fail(f), fake.Say("must not be reached"))
			_, err := r.Stream(context.Background(), ask("q"), nil)
			if err == nil || len(r.srv.Requests()) != 1 {
				t.Errorf("err=%v requests=%d, want one request and an error", err, len(r.srv.Requests()))
			}
		})
	}
}

func TestRetryableTable(t *testing.T) {
	yes, no := true, false
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"429", &APIError{Status: 429, Type: "rate_limit_error"}, true},
		{"529", &APIError{Status: 529, Type: "overloaded_error"}, true},
		{"500", &APIError{Status: 500, Type: "api_error"}, true},
		{"504", &APIError{Status: 504, Type: "timeout_error"}, true},
		{"some 5xx we have no name for", &APIError{Status: 503, Type: "whatever"}, true},
		{"400", &APIError{Status: 400, Type: "invalid_request_error"}, false},
		{"spend cap", &APIError{Status: 429, Type: "rate_limit_error", Code: "enforced_spend_limit_reached"}, false},
		{"should-retry false beats the type", &APIError{Status: 500, Type: "api_error", ShouldRetry: &no}, false},
		{"should-retry true beats the type", &APIError{Status: 400, Type: "invalid_request_error", ShouldRetry: &yes}, true},
		{"idle watchdog", ErrIdle, true},
		{"no headers", ErrNoHeaders, true},
		{"cut stream", ErrIncomplete, true},
		{"cancelled", context.Canceled, false},
		{"deadline", context.DeadlineExceeded, false},
		{"malformed tool call", ErrMalformedToolCall, false},
		{"our own bug", permanent{errors.New("bad")}, false},
	}
	for _, tt := range tests {
		if got := Retryable(tt.err); got != tt.want {
			t.Errorf("%s: Retryable = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestMalformedToolCall(t *testing.T) {
	r := newRig(t, fake.Say("I will read it.").With(fake.Fault{Kind: "malformed_tool"}))
	resp, err := r.Stream(context.Background(), ask("q"), nil)
	if !errors.Is(err, ErrMalformedToolCall) {
		t.Fatalf("err = %v, want ErrMalformedToolCall", err)
	}
	if len(r.srv.Requests()) != 1 {
		t.Errorf("a truncated tool call was retried: %d requests", len(r.srv.Requests()))
	}
	if len(resp.ToolUses()) != 0 {
		t.Error("half a tool call was left in the response: it could not be sent back")
	}
	// the same fault without a stream
	r = newRig(t, fake.Say("").With(fake.Fault{Kind: "malformed_tool"}))
	if _, err := r.Complete(context.Background(), ask("q")); !errors.Is(err, ErrMalformedToolCall) {
		t.Errorf("blocking: err = %v", err)
	}
}

// ---- deadlines

func TestHeaderTimeout(t *testing.T) {
	r := newRig(t, fake.Say("late").With(fake.Fault{Kind: "slow_headers", ForMs: 3000}))
	r.Timeouts.Header = 100 * time.Millisecond
	r.Retry.MaxAttempts = 1
	start := time.Now()
	_, err := r.Stream(context.Background(), ask("q"), nil)
	if !errors.Is(err, ErrNoHeaders) || time.Since(start) > 2*time.Second {
		t.Errorf("err=%v after %v", err, time.Since(start))
	}
}

func TestIdleWatchdogCutsASilentStream(t *testing.T) {
	r := newRig(t, fake.Say("three words then silence").With(fake.Fault{Kind: "stall", AfterChunks: 3, ForMs: 60000}))
	r.Timeouts.Idle = 150 * time.Millisecond
	start := time.Now()
	resp, err := r.Stream(context.Background(), ask("q"), nil)
	if !errors.Is(err, ErrIdle) {
		t.Fatalf("err = %v, want ErrIdle", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("took %v", d)
	}
	if !strings.Contains(err.Error(), "not retried") || resp.Text() != "three words then " {
		t.Errorf("err=%v text=%q", err, resp.Text())
	}
}

// A stream that is long and healthy must be left alone: the clock measures silence, not length.
func TestLongHealthyStreamIsNotKilled(t *testing.T) {
	r := newRig(t, fake.Say("a slow answer that takes a while but never goes quiet for long").With(fake.Fault{Kind: "slow", Seconds: 1.2}))
	r.Timeouts.Idle = 400 * time.Millisecond
	r.Timeouts.Total = 10 * time.Second
	start := time.Now()
	resp, err := r.Stream(context.Background(), ask("q"), nil)
	if err != nil {
		t.Fatalf("a healthy stream was killed after %v: %v", time.Since(start), err)
	}
	if time.Since(start) < time.Second || !strings.HasSuffix(resp.Text(), "for long") {
		t.Errorf("took %v, text %q", time.Since(start), resp.Text())
	}
	if r.httpClient().Timeout != 0 {
		t.Error("http.Client.Timeout is set: it would kill any stream longer than it")
	}
}

func TestTotalDeadlineCoversRetriesAndWaits(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "rate_limit", RetryAfter: 30}), fake.Say("never"))
	r.Timeouts.Total = 500 * time.Millisecond
	start := time.Now()
	_, err := r.Stream(context.Background(), ask("q"), nil)
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("err=%v after %v", err, time.Since(start))
	}
	if !strings.Contains(err.Error(), "deadline of the whole call") {
		t.Errorf("err = %v: should say it did not wait 30s for a call that has 0.5s left", err)
	}

	r = newRig(t, fake.Say("a stalled one").With(fake.Fault{Kind: "stall", AfterChunks: 1, ForMs: 60000}))
	r.Timeouts.Idle = 0
	r.Timeouts.Total = 300 * time.Millisecond
	_, err = r.Stream(context.Background(), ask("q"), nil)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "whole call took longer than") {
		t.Errorf("err = %v", err)
	}
}

func TestAttemptTimeoutIsRetried(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "slow_headers", ForMs: 3000}), fake.Say("quick"))
	r.Timeouts.Attempt = 150 * time.Millisecond
	resp, err := r.Complete(context.Background(), ask("q"))
	if err != nil || resp.Text() != "quick" {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	if len(r.events) != 1 || !errors.Is(r.events[0].Err, ErrAttemptTimeout) {
		t.Errorf("events = %+v", r.events)
	}
}

// ---- Ctrl-C

func TestCancelMidStream(t *testing.T) {
	r := newRig(t, fake.Say("one two three four five six seven eight nine ten"))
	r.srv.Gap = 100 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	n := 0
	start := time.Now()
	resp, err := r.Stream(ctx, ask("q"), func(string) {
		if n++; n == 2 {
			cancel() // "Ctrl-C" after the second word
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if time.Since(start) > time.Second {
		t.Errorf("took %v to stop", time.Since(start))
	}
	if resp.Text() != "one two " || resp.Usage.InputTokens == 0 {
		t.Errorf("text=%q usage=%+v: the words so far and the input count should have been kept", resp.Text(), resp.Usage)
	}
	if len(r.events) != 0 {
		t.Error("a cancelled call was retried")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		for _, l := range r.srv.Log() {
			if strings.Contains(l, "client went away") {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the server never noticed that the client had gone: the connection was not closed")
}

// The wait between attempts must listen to Ctrl-C too. A time.Sleep would not.
func TestCancelDuringBackoffWait(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "rate_limit", RetryAfter: 20}), fake.Say("never"))
	r.Retry.Sleep = nil // the real, interruptible wait
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(150*time.Millisecond, cancel)
	start := time.Now()
	_, err := r.Stream(ctx, ask("q"), nil)
	if !errors.Is(err, context.Canceled) || time.Since(start) > 2*time.Second {
		t.Errorf("err=%v after %v: should have stopped within a moment of the Ctrl-C, not after the 20s retry-after", err, time.Since(start))
	}
}

func TestNeedsMessagesAndKey(t *testing.T) {
	r := newRig(t, fake.Say("x"))
	if _, err := r.Stream(context.Background(), Request{}, nil); !errors.Is(err, ErrNoMessages) {
		t.Errorf("err = %v", err)
	}
	t.Setenv("ANTHROPIC_API_KEY", "")
	_, err := NewFromEnv()
	if err == nil || strings.Contains(err.Error(), "sk-") {
		t.Errorf("err = %v", err)
	}
	t.Setenv("ANTHROPIC_API_KEY", "k")
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1/")
	c, err := NewFromEnv()
	if err != nil || c.BaseURL != "http://127.0.0.1:1" {
		t.Errorf("c=%+v err=%v", c, err)
	}
}

func TestRequestIDsOnErrors(t *testing.T) {
	r := newRig(t, fake.Fail(fake.Fault{Kind: "http", Status: 413, Type: "request_too_large", Message: "too big"}))
	_, err := r.Stream(context.Background(), ask("q"), nil)
	var api *APIError
	if !errors.As(err, &api) || api.RequestID == "" || !strings.Contains(err.Error(), api.RequestID) {
		t.Errorf("err = %v: the request id is what you quote to support", err)
	}
}

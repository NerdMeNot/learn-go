package agent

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
	"gohelp/internal/claude"
)

// fakeTool is a Tool whose behaviour a test supplies.
type fakeTool struct {
	name  string
	risky bool
	run   func(ctx context.Context, in json.RawMessage) (string, error)
	mu    sync.Mutex
	calls int
}

func (f *fakeTool) Name() string            { return f.name }
func (f *fakeTool) Description() string     { return "a tool for tests" }
func (f *fakeTool) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (f *fakeTool) Run(ctx context.Context, in json.RawMessage) (string, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	return f.run(ctx, in)
}
func (f *fakeTool) Calls() int { f.mu.Lock(); defer f.mu.Unlock(); return f.calls }

type riskyTool struct{ *fakeTool }

func (riskyTool) Preview(in json.RawMessage) (string, error) {
	return "about to do: " + string(in), nil
}

func echo(name string) *fakeTool {
	return &fakeTool{name: name, run: func(_ context.Context, in json.RawMessage) (string, error) { return "echo " + string(in), nil }}
}

type rig struct {
	*Session
	srv *fake.Server
}

func newRig(t *testing.T, cfg Config, sc fake.Scenario) *rig {
	t.Helper()
	srv := fake.New(sc)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	c := claude.New(ts.URL, "k")
	c.Retry.MaxAttempts = 1
	cfg.Client = c
	return &rig{NewSession(cfg), srv}
}

func lastRequest(t *testing.T, r *rig) fake.Request {
	t.Helper()
	reqs := r.srv.Requests()
	q, err := reqs[len(reqs)-1].Parsed()
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestLoopRunsToolsAndStopsOnEndTurn(t *testing.T) {
	tool := echo("look")
	r := newRig(t, Config{Tools: NewRegistry(tool)}, fake.Scenario{Turns: []fake.Turn{
		fake.Use("Looking.", fake.Tool("look", map[string]string{"what": "a"}), fake.Tool("look", map[string]string{"what": "b"})),
		fake.Say("Found it."),
	}})
	var streamed strings.Builder
	text, err := r.Answer(context.Background(), "find it", func(d string) { streamed.WriteString(d) })
	if err != nil {
		t.Fatal(err)
	}
	if text != "Looking.\nFound it." || streamed.String() != "Looking.Found it." {
		t.Errorf("text=%q streamed=%q", text, streamed.String())
	}
	if tool.Calls() != 2 {
		t.Errorf("calls = %d", tool.Calls())
	}
	// The second request carries the whole story: question, the assistant's tool_use turn, ONE user
	// message with both results (in order).
	q := lastRequest(t, r)
	if len(q.Messages) != 3 || q.Messages[2].Role != "user" {
		t.Fatalf("messages = %d: %+v", len(q.Messages), q.Messages)
	}
	c := string(q.Messages[2].Content)
	if strings.Count(c, `"type":"tool_result"`) != 2 || strings.Index(c, `echo {\"what\":\"a\"}`) > strings.Index(c, `echo {\"what\":\"b\"}`) {
		t.Errorf("results: %s", c)
	}
	if h := r.History(); len(h) != 4 || h[3].Role != claude.RoleAssistant {
		t.Errorf("history has %d messages, want question, tool_use, results, answer", len(h))
	}
	if u := r.Usage(); u.OutputTokens == 0 || u.InputTokens == 0 {
		t.Errorf("usage = %+v: both requests should have been counted", u)
	}
}

func TestHistoryCarriesOverBetweenAnswers(t *testing.T) {
	one, three := 1, 3
	r := newRig(t, Config{}, fake.Scenario{Turns: []fake.Turn{
		{Text: "one", Expect: &fake.Expect{Messages: &one}},
		{Text: "two", Expect: &fake.Expect{Messages: &three}, Usage: &fake.Usage{InputTokens: new(int)}},
	}})
	for _, q := range []string{"first", "second"} {
		if _, err := r.Answer(context.Background(), q, nil); err != nil {
			t.Fatal(err) // the fake answers 400 if the second request did not carry the first exchange
		}
	}
	if len(r.History()) != 4 {
		t.Errorf("history = %d messages", len(r.History()))
	}
	r.Reset()
	if len(r.History()) != 0 || r.Usage().InputTokens == 0 {
		t.Errorf("Reset must forget the conversation and keep the cost")
	}
}

func TestRiskyToolsAreDeniedUnlessConfirmed(t *testing.T) {
	scenario := func() fake.Scenario {
		return fake.Scenario{Turns: []fake.Turn{
			fake.Use("", fake.Tool("rm", map[string]string{"path": "x"})),
			fake.Say("ok"),
		}}
	}
	tests := []struct {
		name    string
		confirm ConfirmFunc
		ran     int
		denied  bool
	}{
		{"no hook: the default is no", nil, 0, true},
		{"the user says no", func(context.Context, ConfirmRequest) (bool, error) { return false, nil }, 0, true},
		{"the user says yes", ApproveAll, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := riskyTool{echo("rm")}
			var asked []ConfirmRequest
			cfg := Config{Tools: NewRegistry(tool), Confirm: tt.confirm}
			if tt.confirm != nil {
				inner := tt.confirm
				cfg.Confirm = func(ctx context.Context, r ConfirmRequest) (bool, error) {
					asked = append(asked, r)
					return inner(ctx, r)
				}
			}
			r := newRig(t, cfg, scenario())
			if _, err := r.Answer(context.Background(), "clean up", nil); err != nil {
				t.Fatal(err)
			}
			if tool.Calls() != tt.ran {
				t.Errorf("ran %d times, want %d", tool.Calls(), tt.ran)
			}
			result := string(lastRequest(t, r).Messages[2].Content)
			if got := strings.Contains(result, "the user said no to this"); got != tt.denied {
				t.Errorf("model told it was denied = %v, want %v: %s", got, tt.denied, result)
			}
			if tt.denied && !strings.Contains(result, `"is_error":true`) {
				t.Errorf("a denial must be an is_error result: %s", result)
			}
			if tt.confirm != nil && (len(asked) != 1 || !strings.Contains(asked[0].Preview, `about to do: {"path":"x"}`)) {
				t.Errorf("asked = %+v: the person must see what is about to happen", asked)
			}
		})
	}
}

func TestToolFailuresGoBackToTheModel(t *testing.T) {
	bad := &fakeTool{name: "bad", run: func(context.Context, json.RawMessage) (string, error) {
		return "partial output", errors.New("exit status 1")
	}}
	boom := &fakeTool{name: "boom", run: func(context.Context, json.RawMessage) (string, error) { panic("oops") }}
	r := newRig(t, Config{Tools: NewRegistry(bad, boom)}, fake.Scenario{Turns: []fake.Turn{
		fake.Use("", fake.Tool("bad", nil), fake.Tool("boom", nil), fake.Tool("nothing_like_it", nil)),
		fake.Say("I see."),
	}})
	if _, err := r.Answer(context.Background(), "go", nil); err != nil {
		t.Fatalf("a failing tool ended the conversation: %v", err)
	}
	c := string(lastRequest(t, r).Messages[2].Content)
	for _, want := range []string{"partial output\\nexit status 1", "tool boom panicked: oops", "there is no tool called \\\"nothing_like_it\\\" (the tools are: bad, boom)"} {
		if !strings.Contains(c, want) {
			t.Errorf("missing %q in %s", want, c)
		}
	}
	if strings.Count(c, `"is_error":true`) != 3 {
		t.Errorf("all three should be is_error results: %s", c)
	}
}

func TestToolResultsAreClipped(t *testing.T) {
	big := &fakeTool{name: "big", run: func(context.Context, json.RawMessage) (string, error) {
		return strings.Repeat("a", 30_000) + "THE END", nil
	}}
	r := newRig(t, Config{Tools: NewRegistry(big), MaxResult: 1000}, fake.Scenario{Turns: []fake.Turn{fake.Use("", fake.Tool("big", nil)), fake.Say("ok")}})
	if _, err := r.Answer(context.Background(), "go", nil); err != nil {
		t.Fatal(err)
	}
	c := string(lastRequest(t, r).Messages[2].Content)
	if len(c) > 1500 || !strings.Contains(c, "THE END") || !strings.Contains(c, "bytes cut from the middle") {
		t.Errorf("len=%d: the end of the output (where the error usually is) must survive: %.200s", len(c), c)
	}
}

func TestClip(t *testing.T) {
	if Clip("short", 100) != "short" || Clip("anything", 0) != "anything" {
		t.Error("short or unlimited text must pass through")
	}
	s := strings.Repeat("x", 100) + "MIDDLE" + strings.Repeat("y", 100)
	got := Clip(s, 100)
	if !strings.HasPrefix(got, strings.Repeat("x", 50)) || !strings.HasSuffix(got, strings.Repeat("y", 50)) || strings.Contains(got, "MIDDLE") || !strings.Contains(got, "106 bytes cut") {
		t.Errorf("got %q", got)
	}
}

func TestTurnLimit(t *testing.T) {
	tool := echo("again")
	r := newRig(t, Config{Tools: NewRegistry(tool), MaxTurns: 3}, fake.Scenario{
		Turns:      []fake.Turn{fake.Use("", fake.Tool("again", nil))},
		RepeatLast: true,
	})
	_, err := r.Answer(context.Background(), "go", nil)
	if !errors.Is(err, ErrTooManyTurns) || tool.Calls() != 3 || len(r.srv.Requests()) != 3 {
		t.Errorf("err=%v calls=%d requests=%d", err, tool.Calls(), len(r.srv.Requests()))
	}
	if len(r.History()) != 0 {
		t.Error("a failed answer left its turns in the history")
	}
}

func TestTruncatedAndMalformedAnswers(t *testing.T) {
	r := newRig(t, Config{}, fake.Scenario{Turns: []fake.Turn{
		{Text: "a long answer cut short", StopReason: "max_tokens"},
		fake.Say("I will read it.").With(fake.Fault{Kind: "malformed_tool"}),
		fake.Say("fine"),
	}})
	text, err := r.Answer(context.Background(), "q", nil)
	if !errors.Is(err, ErrTruncated) || text != "a long answer cut short" {
		t.Errorf("text=%q err=%v", text, err)
	}
	if _, err := r.Answer(context.Background(), "q", nil); !errors.Is(err, claude.ErrMalformedToolCall) {
		t.Errorf("err=%v", err)
	}
	if _, err := r.Answer(context.Background(), "q", nil); err != nil || len(r.History()) != 2 {
		t.Errorf("the session did not recover: err=%v history=%d", err, len(r.History()))
	}
}

// ---- cancellation: the reason Answer is all-or-nothing

func TestCancelledAnswerLeavesAUsableHistory(t *testing.T) {
	started := make(chan struct{})
	slow := &fakeTool{name: "slow", run: func(ctx context.Context, _ json.RawMessage) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}}
	r := newRig(t, Config{Tools: NewRegistry(slow)}, fake.Scenario{Turns: []fake.Turn{
		fake.Use("Running it.", fake.Tool("slow", nil)),
		fake.Say("a fresh answer"),
	}})
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-started; cancel() }() // Ctrl-C while the tool is running
	text, err := r.Answer(ctx, "go", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if text != "Running it." || len(r.History()) != 0 {
		t.Errorf("text=%q history=%d", text, len(r.History()))
	}
	// The next question must work. If the dangling tool_use had been kept, the API would refuse
	// this request with a 400 ("tool_use ids were found without tool_result blocks").
	if got, err := r.Answer(context.Background(), "try again", nil); err != nil || got != "a fresh answer" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestCancelMidStream(t *testing.T) {
	r := newRig(t, Config{}, fake.Scenario{Turns: []fake.Turn{fake.Say("one two three four five six seven eight"), fake.Say("next")}})
	r.srv.Gap = 50 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	n := 0
	start := time.Now()
	text, err := r.Answer(ctx, "go", func(string) {
		if n++; n == 3 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
		t.Fatalf("err=%v after %v", err, time.Since(start))
	}
	if text != "one two three " {
		t.Errorf("text = %q: the words that had arrived should come back with the error", text)
	}
	if u := r.Usage(); u.InputTokens == 0 {
		t.Error("a cancelled attempt still cost its input tokens")
	}
	if _, err := r.Answer(context.Background(), "again", nil); err != nil {
		t.Fatal(err)
	}
}

func TestAnswersTakeTurns(t *testing.T) {
	r := newRig(t, Config{}, fake.Scenario{Turns: []fake.Turn{fake.Say("a b c d e f g h"), fake.Say("second")}})
	r.srv.Gap = 40 * time.Millisecond
	first := make(chan error, 1)
	started := make(chan struct{}, 1)
	ctx1, cancel1 := context.WithCancel(context.Background())
	go func() {
		_, err := r.Answer(ctx1, "one", func(string) {
			select {
			case started <- struct{}{}:
			default:
			}
		})
		first <- err
	}()
	<-started

	// A second question while the first is running waits for it. Here the voice pattern: cancel the old, ask the new.
	cancel1()
	got, err := r.Answer(context.Background(), "two", nil)
	if err != nil || got != "second" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Errorf("first: %v", err)
	}
	if len(r.History()) != 2 {
		t.Errorf("history = %d: only the second question should have been kept", len(r.History()))
	}

	// A waiting Answer gives up when its own context ends.
	r2 := newRig(t, Config{}, fake.Scenario{Turns: []fake.Turn{fake.Say("a b c d e f g h")}, RepeatLast: true})
	r2.srv.Gap = 100 * time.Millisecond
	go r2.Answer(context.Background(), "long", nil)
	time.Sleep(100 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := r2.Answer(ctx, "impatient", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry(echo("a"), echo("b"))
	if err := r.Add(echo("a")); err == nil {
		t.Error("two tools with one name were accepted")
	}
	if got := strings.Join(r.Names(), ","); got != "a,b" {
		t.Errorf("names = %s", got)
	}
	defs := r.Defs()
	if len(defs) != 2 || defs[0].Name != "a" || len(defs[0].InputSchema) == 0 {
		t.Errorf("defs = %+v", defs)
	}
	var nilReg *Registry
	if nilReg.Defs() != nil || len(nilReg.Names()) != 0 {
		t.Error("a nil registry must mean no tools")
	}
}

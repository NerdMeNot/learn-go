package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fakeclaude/fake"
)

func serve(t *testing.T, turns ...fake.Turn) {
	t.Helper()
	ts := httptest.NewServer(fake.New(fake.Scenario{Turns: turns, RepeatLast: true}))
	t.Cleanup(ts.Close)
	t.Setenv("ANTHROPIC_BASE_URL", ts.URL)
	t.Setenv("ANTHROPIC_API_KEY", "stand-in-key")
}

func runAsk(ctx context.Context, args ...string) (code int, out, errOut string) {
	var o, e bytes.Buffer
	code = run(ctx, args, strings.NewReader(""), &o, &e)
	return code, o.String(), e.String()
}

func TestAskPrintsTheAnswerAndTheCost(t *testing.T) {
	serve(t, fake.Say("A goroutine is a function running concurrently."))
	code, out, errOut := runAsk(context.Background(), "ask", "what", "is", "a", "goroutine?")
	if code != 0 || strings.TrimSpace(out) != "A goroutine is a function running concurrently." {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.HasPrefix(errOut, "tokens: ") || !strings.Contains(errOut, "$0.") {
		t.Errorf("stderr = %q, want the cost line there (so a pipe gets only the answer)", errOut)
	}
}

func TestAskWithNoKeyOrNoQuestion(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	if code, _, errOut := runAsk(context.Background(), "ask", "hi"); code != 1 || !strings.Contains(errOut, "ANTHROPIC_API_KEY") {
		t.Errorf("code=%d err=%q", code, errOut)
	}
	if code, _, _ := runAsk(context.Background(), "ask"); code != 2 {
		t.Errorf("code=%d", code)
	}
	if code, _, _ := runAsk(context.Background()); code != 2 {
		t.Errorf("code=%d", code)
	}
}

func TestAskSaysWhenItRetries(t *testing.T) {
	serve(t, fake.Fail(fake.Fault{Kind: "overloaded"}), fake.Say("fine"))
	code, out, errOut := runAsk(context.Background(), "ask", "-tries", "3", "hi")
	if code != 0 || !strings.Contains(out, "fine") || !strings.Contains(errOut, "attempt 1 failed: 529 overloaded_error") {
		t.Errorf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestAskStopsOnCtrlC(t *testing.T) {
	serve(t, fake.Say("one two three four five six seven eight nine ten").With(fake.Fault{Kind: "slow", Seconds: 5}))
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(800*time.Millisecond, cancel)
	start := time.Now()
	code, out, errOut := runAsk(ctx, "ask", "hi")
	if code != 130 || time.Since(start) > 2*time.Second {
		t.Errorf("code=%d after %v", code, time.Since(start))
	}
	if !strings.Contains(errOut, "stopped by Ctrl-C") || !strings.Contains(errOut, "input_tokens=") || out == "\n" {
		t.Errorf("out=%q err=%q", out, errOut)
	}
}

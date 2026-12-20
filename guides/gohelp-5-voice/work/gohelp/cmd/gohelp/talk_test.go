package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"fakeclaude/fake"
)

// talk runs gohelp talk with a pipe for stdin, so that lines can be sent while an answer is running.
func talk(t *testing.T, script func(say func(string)), args ...string) result {
	t.Helper()
	pr, pw := io.Pipe()
	var o, e bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- run(context.Background(), append([]string{"talk"}, args...), env{in: pr, out: &lockedBuf{w: &o}, err: &lockedBuf{w: &e}, interrupts: make(chan os.Signal)})
	}()
	script(func(s string) { io.WriteString(pw, s+"\n") })
	pw.Close()
	select {
	case code := <-done:
		return result{code, o.String(), e.String()}
	case <-time.After(20 * time.Second):
		t.Fatal("talk did not finish")
		return result{}
	}
}

func TestTalkBargeIn(t *testing.T) {
	srv := serve(t, fake.Scenario{Turns: []fake.Turn{
		fake.Say("A goroutine is a function running at the same time as other functions in the same program, scheduled by the Go runtime").With(fake.Fault{Kind: "slow", Seconds: 4}),
		fake.Say("A channel passes values between goroutines."),
	}})
	r := talk(t, func(say func(string)) {
		say("what is a goroutine")
		time.Sleep(900 * time.Millisecond) // part of the answer has been spoken
		say("no wait, what is a channel")
		time.Sleep(300 * time.Millisecond)
	})
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	for _, want := range []string{"heard: what is a goroutine\nsay: A goroutine", "[interrupted]\nheard: no wait", "say: A channel passes values between goroutines.\n"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("out lacks %q:\n%s", want, r.out)
		}
	}
	if strings.Contains(r.out, "Go runtime") {
		t.Errorf("the end of the interrupted answer was spoken:\n%s", r.out)
	}
	// the second request carries only the second question
	reqs := srv.Requests()
	if len(reqs) != 2 || strings.Contains(string(reqs[1].Body), "what is a goroutine") {
		t.Errorf("%d requests; the interrupted question is still in the history", len(reqs))
	}
	if !strings.HasPrefix(r.err, "tokens: ") {
		t.Errorf("stderr: %q", r.err)
	}
}

func TestTalkRefusesToolsItCannotAskAbout(t *testing.T) {
	serveScenario(t, "unknown-tool") // asks for delete_file, which is no tool
	r := talk(t, func(say func(string)) { say("clean up please") }, "-with-tools")
	if r.code != 0 || strings.Contains(r.out, "allow?") {
		t.Errorf("exit %d: %s", r.code, r.out)
	}
}

type lockedBuf struct{ w *bytes.Buffer }

var bufMu = make(chan struct{}, 1)

func (l *lockedBuf) Write(b []byte) (int, error) {
	bufMu <- struct{}{}
	defer func() { <-bufMu }()
	return l.w.Write(b)
}

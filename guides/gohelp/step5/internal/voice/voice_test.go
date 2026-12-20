package voice

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"fakeclaude/fake"
	"gohelp/internal/agent"
	"gohelp/internal/claude"
)

var bg = context.Background()

// A real agent.Session talking to fakeclaude. The answer is a stream of words spread over `seconds`.
type rig struct {
	sess *agent.Session
	srv  *fake.Server
	ts   *httptest.Server
	c    *claude.Client
}

func newRig(t *testing.T, tools []agent.Tool, turns ...fake.Turn) *rig {
	t.Helper()
	srv := fake.New(fake.Scenario{Turns: turns})
	ts := httptest.NewServer(srv)
	c := claude.New(ts.URL, "k")
	c.Retry.MaxAttempts = 1
	cfg := agent.Config{Client: c}
	if len(tools) > 0 {
		cfg.Tools = agent.NewRegistry(tools...)
	}
	r := &rig{agent.NewSession(cfg), srv, ts, c}
	t.Cleanup(func() { ts.Close() })
	return r
}

func slow(text string, seconds int) fake.Turn {
	return fake.Say(text).With(fake.Fault{Kind: "slow", Seconds: float64(seconds)})
}

const sentence = "one two three four five six seven eight nine ten eleven twelve"

// recorder is a Handler that remembers what it was given and when.
type recorder struct {
	mu     sync.Mutex
	deltas []string
	at     []time.Time
	done   int
	text   string
	err    error
	doneAt time.Time
}

func (r *recorder) handler() Handler {
	return Handler{
		OnDelta: func(d string) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.done > 0 {
				panic("a delta after OnDone")
			}
			r.deltas, r.at = append(r.deltas, d), append(r.at, time.Now())
		},
		OnDone: func(text string, err error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.done++
			r.text, r.err, r.doneAt = text, err, time.Now()
		},
	}
}

func (r *recorder) count() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.deltas) }

func (r *recorder) waitDeltas(t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for r.count() < n {
		if time.Now().After(deadline) {
			t.Fatalf("only %d deltas after 5s", r.count())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// goroutinesInside lists the goroutines that are executing this program's own code (voice, agent, claude, or
// the test's handlers), the ones that would be a leak. The test server's and the HTTP stack's are not listed.
func goroutinesInside() []string {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	var found []string
	for _, g := range strings.Split(string(buf), "\n\n") {
		if strings.Contains(g, "gohelp/internal/voice.(*Responder).run") || strings.Contains(g, "gohelp/internal/agent.(*Session).Answer") ||
			strings.Contains(g, "gohelp/internal/claude.(*Client).Stream") {
			found = append(found, g)
		}
	}
	return found
}

func noLeaks(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		left := goroutinesInside()
		if len(left) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d goroutine(s) left behind:\n%s", len(left), strings.Join(left, "\n\n"))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// ---- 1. deltas come as the model writes, not at the end

func TestDeltasArriveAsTheyAreWritten(t *testing.T) {
	r := newRig(t, nil, slow(sentence, 2))
	resp := NewResponder(r.sess)
	defer resp.Close()
	var rec recorder
	start := time.Now()
	turn, err := resp.Ask(bg, "count", rec.handler())
	if err != nil {
		t.Fatal(err)
	}
	text, err := turn.Wait()
	if err != nil || text != sentence {
		t.Fatalf("text=%q err=%v", text, err)
	}
	if got := strings.Join(rec.deltas, ""); got != sentence {
		t.Errorf("the deltas add up to %q", got)
	}
	if rec.done != 1 {
		t.Errorf("OnDone %d times", rec.done)
	}
	first, last := rec.at[0].Sub(start), rec.at[len(rec.at)-1].Sub(start)
	if first > 600*time.Millisecond || last < 1200*time.Millisecond || len(rec.deltas) < 6 {
		t.Errorf("%d deltas, first after %v, last after %v: the first word must not wait for the last", len(rec.deltas), first, last)
	}
	if !rec.doneAt.After(rec.at[len(rec.at)-1]) && !rec.doneAt.Equal(rec.at[len(rec.at)-1]) {
		t.Error("OnDone came before the last delta")
	}
	noLeaks(t)
}

// ---- 2. barge-in: the person talks over the answer

func TestInterruptStopsTheAnswerAndTheNextOneWorks(t *testing.T) {
	r := newRig(t, nil, slow(sentence, 4), fake.Say("second answer"))
	resp := NewResponder(r.sess)
	defer resp.Close()
	var first recorder
	turn, _ := resp.Ask(bg, "tell me something long", first.handler())
	first.waitDeltas(t, 3)

	start := time.Now()
	resp.Interrupt()
	if time.Since(start) > 500*time.Millisecond {
		t.Errorf("Interrupt took %v", time.Since(start))
	}
	n := first.count()
	if first.done != 1 || !errors.Is(first.err, context.Canceled) {
		t.Fatalf("done=%d err=%v: the interrupted turn must say it was cancelled, once", first.done, first.err)
	}
	if first.text == "" || first.text == sentence || !strings.HasPrefix(sentence, strings.TrimSpace(first.text)) {
		t.Errorf("text = %q: what had arrived, no more", first.text)
	}
	time.Sleep(400 * time.Millisecond) // the stream would have gone on for seconds
	if first.count() != n {
		t.Errorf("%d more words of the old answer were delivered after Interrupt returned", first.count()-n)
	}
	if _, err := turn.Wait(); !errors.Is(err, context.Canceled) {
		t.Errorf("Wait: %v", err)
	}
	if h := r.sess.History(); len(h) != 0 {
		t.Errorf("history has %d messages: an interrupted answer must leave none", len(h))
	}

	var second recorder
	turn2, _ := resp.Ask(bg, "something short", second.handler())
	if text, err := turn2.Wait(); err != nil || text != "second answer" {
		t.Fatalf("text=%q err=%v", text, err)
	}
	if h := r.sess.History(); len(h) != 2 {
		t.Errorf("history = %d messages, want the second exchange only", len(h))
	}
	// The server saw the first request, then the second, whose body does not mention the interrupted question.
	reqs := r.srv.Requests()
	if len(reqs) != 2 || strings.Contains(string(reqs[1].Body), "tell me something long") {
		t.Errorf("%d requests; the second carries the cancelled question", len(reqs))
	}
	noLeaks(t)
}

// Asking while an answer is running IS the interruption: the old turn finishes (OnDone) before the new one starts.
func TestAskingTalksOverTheOldAnswer(t *testing.T) {
	r := newRig(t, nil, slow(sentence, 4), fake.Say("the new answer"))
	resp := NewResponder(r.sess)
	defer resp.Close()

	var mu sync.Mutex
	var events []string
	log := func(s string) { mu.Lock(); events = append(events, s); mu.Unlock() }
	oldH := Handler{OnDelta: func(string) { log("old-delta") }, OnDone: func(string, error) { log("old-done") }}
	newH := Handler{OnDelta: func(string) { log("new-delta") }, OnDone: func(string, error) { log("new-done") }}

	old, _ := resp.Ask(bg, "long please", oldH)
	for deadline := time.Now().Add(3 * time.Second); ; {
		mu.Lock()
		n := len(events)
		mu.Unlock()
		if n >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no deltas")
		}
		time.Sleep(5 * time.Millisecond)
	}
	nw, err := resp.Ask(bg, "never mind, something else", newH)
	if err != nil {
		t.Fatal(err)
	}
	text, err := nw.Wait()
	if err != nil || text != "the new answer" {
		t.Fatalf("text=%q err=%v", text, err)
	}
	if _, err := old.Wait(); !errors.Is(err, context.Canceled) {
		t.Errorf("old: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	oldDone, firstNew := -1, -1
	for i, e := range events {
		if e == "old-done" {
			oldDone = i
		}
		if strings.HasPrefix(e, "new-") && firstNew < 0 {
			firstNew = i
		}
		if strings.HasPrefix(e, "old-delta") && oldDone >= 0 {
			t.Errorf("an old delta after old-done: %v", events)
		}
	}
	if oldDone < 0 || firstNew < oldDone {
		t.Errorf("the old turn must be over before the new one speaks: %v", events)
	}
	if events[len(events)-1] != "new-done" {
		t.Errorf("events: %v", events)
	}
	noLeaks(t)
}

// Three questions in quick succession: only the last gets answered, each earlier one is cancelled exactly once.
func TestRapidAsks(t *testing.T) {
	r := newRig(t, nil, slow(sentence, 3), slow(sentence, 3), fake.Say("last"))
	resp := NewResponder(r.sess)
	defer resp.Close()
	var recs [3]recorder
	var turns [3]*Turn
	for i := range recs {
		turns[i], _ = resp.Ask(bg, "q", recs[i].handler())
		time.Sleep(60 * time.Millisecond)
	}
	text, err := turns[2].Wait()
	if err != nil || text != "last" {
		t.Fatalf("text=%q err=%v", text, err)
	}
	for i := 0; i < 2; i++ {
		turns[i].Wait()
		if recs[i].done != 1 || !errors.Is(recs[i].err, context.Canceled) {
			t.Errorf("turn %d: done=%d err=%v", i, recs[i].done, recs[i].err)
		}
	}
	if len(r.sess.History()) != 2 {
		t.Errorf("history = %d", len(r.sess.History()))
	}
	noLeaks(t)
}

// ---- 3. a tool is running when the person starts talking

func TestInterruptReachesARunningTool(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	tool := &blockingTool{started, stopped}
	r := newRig(t, []agent.Tool{tool},
		fake.Use("Checking.", fake.Tool("block", nil)),
		fake.Say("unused"),
		fake.Say("fresh"))
	resp := NewResponder(r.sess)
	defer resp.Close()
	var rec recorder
	resp.Ask(bg, "check the thing", rec.handler())
	<-started
	start := time.Now()
	resp.Interrupt()
	select {
	case <-stopped:
	default:
		t.Error("Interrupt returned but the tool is still running")
	}
	if time.Since(start) > time.Second || !errors.Is(rec.err, context.Canceled) {
		t.Errorf("after %v, err=%v", time.Since(start), rec.err)
	}
	if rec.text != "Checking." {
		t.Errorf("text = %q: the words before the tool were already spoken", rec.text)
	}
	if h := r.sess.History(); len(h) != 0 {
		t.Errorf("history has %d messages: a tool_use without its result would be refused by the API", len(h))
	}
	turn, _ := resp.Ask(bg, "again", (&recorder{}).handler())
	if text, err := turn.Wait(); err != nil || text == "" {
		t.Errorf("the next question after an interrupted tool call: text=%q err=%v", text, err)
	}
	noLeaks(t)
}

type blockingTool struct{ started, stopped chan struct{} }

func (blockingTool) Name() string            { return "block" }
func (blockingTool) Description() string     { return "waits until it is cancelled" }
func (blockingTool) Schema() json.RawMessage { return json.RawMessage(`{"type":"object"}`) }
func (b *blockingTool) Run(ctx context.Context, _ json.RawMessage) (string, error) {
	close(b.started)
	<-ctx.Done()
	close(b.stopped)
	return "", ctx.Err()
}

// ---- 4. closing

func TestClose(t *testing.T) {
	r := newRig(t, nil, slow(sentence, 5))
	resp := NewResponder(r.sess)
	var rec recorder
	resp.Ask(bg, "long", rec.handler())
	rec.waitDeltas(t, 2)
	start := time.Now()
	resp.Close()
	if time.Since(start) > time.Second || rec.done != 1 {
		t.Errorf("Close took %v, OnDone %d times", time.Since(start), rec.done)
	}
	noLeaks(t)
	if _, err := resp.Ask(bg, "more", Handler{}); !errors.Is(err, ErrClosed) {
		t.Errorf("Ask after Close: %v", err)
	}
	resp.Close() // twice is fine
	resp.Interrupt()
	NewResponder(r.sess).Interrupt() // nothing running is fine too
}

func TestTheCallerContextEndsATurn(t *testing.T) {
	r := newRig(t, nil, slow(sentence, 5))
	resp := NewResponder(r.sess)
	defer resp.Close()
	ctx, cancel := context.WithCancel(bg)
	var rec recorder
	turn, _ := resp.Ask(ctx, "long", rec.handler())
	rec.waitDeltas(t, 1)
	cancel() // the call ended
	if _, err := turn.Wait(); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	// An Ask whose context is already over never reaches the model.
	dead, cancel2 := context.WithCancel(bg)
	cancel2()
	n := len(r.srv.Requests())
	turn, _ = resp.Ask(dead, "too late", (&recorder{}).handler())
	if _, err := turn.Wait(); !errors.Is(err, context.Canceled) || len(r.srv.Requests()) != n {
		t.Errorf("err=%v, requests %d -> %d", err, n, len(r.srv.Requests()))
	}
	noLeaks(t)
}

func TestFailuresAreReportedOnce(t *testing.T) {
	r := newRig(t, nil, fake.Say("x").With(fake.Fault{Kind: "server_error"}))
	resp := NewResponder(r.sess)
	defer resp.Close()
	var rec recorder
	turn, _ := resp.Ask(bg, "q", rec.handler())
	_, err := turn.Wait()
	var api *claude.APIError
	if !errors.As(err, &api) || rec.done != 1 || rec.err == nil {
		t.Errorf("err=%v done=%d", err, rec.done)
	}
	noLeaks(t)
}

func TestAHandlerThatPanicsDoesNotTakeTheProgramDown(t *testing.T) {
	r := newRig(t, nil, fake.Say("hello there"))
	resp := NewResponder(r.sess)
	defer resp.Close()
	var done sync.WaitGroup
	done.Add(1)
	turn, _ := resp.Ask(bg, "q", Handler{
		OnDelta: func(string) { panic("speaker crashed") },
		OnDone:  func(string, error) { done.Done() },
	})
	_, err := turn.Wait()
	done.Wait()
	if err == nil || !strings.Contains(err.Error(), "speaker crashed") {
		t.Errorf("err = %v", err)
	}
	noLeaks(t)
}

// The Answerer is an interface so the seam can be tested without a model; this is the cheapest possible check
// that the ordering guarantees hold for any implementation.
type stubAnswerer struct{ deltas []string }

func (s stubAnswerer) Answer(ctx context.Context, _ string, on func(string)) (string, error) {
	for _, d := range s.deltas {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(10 * time.Millisecond):
			on(d)
		}
	}
	return strings.Join(s.deltas, ""), nil
}

func TestNoWordIsDeliveredAfterCancelReturns(t *testing.T) {
	for i := 0; i < 50; i++ {
		resp := NewResponder(stubAnswerer{[]string{"a", "b", "c", "d", "e", "f", "g", "h"}})
		var rec recorder
		turn, _ := resp.Ask(bg, "q", rec.handler())
		time.Sleep(time.Duration(i%7) * 8 * time.Millisecond)
		turn.Cancel()
		n := rec.count() // taken after Cancel returned
		turn.Wait()
		if rec.count() != n {
			t.Fatalf("iteration %d: %d words arrived after Cancel returned", i, rec.count()-n)
		}
		resp.Close()
	}
	noLeaks(t)
}

// An Answerer that does not serialize its callers (Session does, with its own lock) must still never have two
// turns talking at once: the Responder waits for the old turn to finish before it starts the new one.
type unserialized struct{}

func (unserialized) Answer(ctx context.Context, text string, on func(string)) (string, error) {
	if text == "old" {
		on("old words")
		<-ctx.Done()
		time.Sleep(50 * time.Millisecond) // cleaning up after the cancel takes a while
		return "old words", ctx.Err()
	}
	on("new words")
	return "new words", nil
}

func TestTheNewTurnWaitsForTheOldOneToFinish(t *testing.T) {
	resp := NewResponder(unserialized{})
	defer resp.Close()
	var mu sync.Mutex
	var events []string
	h := func(name string) Handler {
		return Handler{
			OnDelta: func(string) { mu.Lock(); events = append(events, name+"-delta"); mu.Unlock() },
			OnDone:  func(string, error) { mu.Lock(); events = append(events, name+"-done"); mu.Unlock() },
		}
	}
	resp.Ask(bg, "old", h("old"))
	time.Sleep(30 * time.Millisecond)
	nw, _ := resp.Ask(bg, "new", h("new"))
	nw.Wait()
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(events, " "); got != "old-delta old-done new-delta new-done" {
		t.Errorf("events: %s", got)
	}
}

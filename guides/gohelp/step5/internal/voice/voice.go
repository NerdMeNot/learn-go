// Package voice is the seam between a voice pipeline and the agent: the part of a voice assistant that is
// not audio. Speech-to-text hands it what the person said; it hands the answer, word by word as the model
// writes it, to whatever speaks (text-to-speech); and when the person starts talking over the answer, it
// stops the answer, completely, and starts the next one.
//
// It does no audio and no networking, and it knows nothing about LiveKit, WebRTC or any speech service. It is
// built on agent.Session.Answer, which has the three properties the seam needs:
//
//   - deltas: the text arrives in pieces while the model is still writing;
//   - cancel: a cancelled context stops the request, the tools and the stream, and returns;
//   - all or nothing: a cancelled answer leaves the history as it was before the question, so the next question
//     works (a half-finished tool call left in the history is refused by the API).
//
// What this package adds is the ordering that a speaker needs: after an interruption, no word of the old answer
// is delivered, the old turn has finished (so the session is free), and exactly one OnDone arrives per turn.
package voice

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Answerer is what the seam needs from the agent. *agent.Session satisfies it.
type Answerer interface {
	Answer(ctx context.Context, userText string, onDelta func(string)) (string, error)
}

// ErrClosed is returned by Ask after Close.
var ErrClosed = errors.New("voice: the responder is closed")

// Handler receives what happens in one turn. Its methods run on the turn's own goroutine, one at a time, in
// order: OnDelta zero or more times, then OnDone once. They must return quickly (hand work to a queue) and must
// not call Cancel, Interrupt, Close or Ask on the Responder or the Turn they belong to: they run while the
// turn holds the lock that makes "no word after an interruption" true, so that would wait for itself.
type Handler struct {
	OnDelta func(text string) // a piece of the answer, as it arrives
	// OnDone is called once, after the last OnDelta: text is everything that was written, err is nil, or
	// context.Canceled if the turn was interrupted (text is then what had arrived by then), or why the
	// answer failed.
	OnDone func(text string, err error)
}

// Responder runs one turn at a time. Asking while a turn is running interrupts it first: that is barge-in.
// It is safe for concurrent use.
type Responder struct {
	a Answerer

	mu     sync.Mutex
	cur    *Turn
	closed bool
}

func NewResponder(a Answerer) *Responder { return &Responder{a: a} }

// Turn is one question and its answer.
type Turn struct {
	cancel context.CancelFunc
	done   chan struct{}

	mu        sync.Mutex // held while a Handler method runs
	cancelled bool

	text string
	err  error
}

// Ask starts answering userText and returns at once. If a turn is running it is interrupted, and the new turn
// begins only after the old one has finished: the Handler of the old turn gets its OnDone before the new one
// gets anything. ctx bounds the turn (a call that ends); it is not what Cancel cancels.
func (r *Responder) Ask(ctx context.Context, userText string, h Handler) (*Turn, error) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, ErrClosed
	}
	prev := r.cur
	tctx, cancel := context.WithCancel(ctx)
	t := &Turn{cancel: cancel, done: make(chan struct{})}
	r.cur = t
	r.mu.Unlock()

	if prev != nil {
		prev.Cancel() // returns when no more words of prev will be delivered
	}
	go r.run(tctx, t, prev, userText, h)
	return t, nil
}

func (r *Responder) run(ctx context.Context, t *Turn, prev *Turn, userText string, h Handler) {
	defer close(t.done)
	defer t.cancel() // release the context's resources when the turn is over
	if prev != nil {
		<-prev.done // the old answer is over and rolled back: the session is free
	}
	var text string
	var err error
	func() {
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("voice: the answer panicked: %v", p)
			}
		}()
		if ctx.Err() != nil {
			err = context.Cause(ctx)
			return
		}
		text, err = r.a.Answer(ctx, userText, func(d string) {
			t.mu.Lock()
			defer t.mu.Unlock()
			if t.cancelled || h.OnDelta == nil {
				return // an answer that was interrupted is not spoken
			}
			h.OnDelta(d)
		})
	}()
	t.text, t.err = text, err
	t.mu.Lock()
	defer t.mu.Unlock()
	if h.OnDone != nil {
		h.OnDone(text, err)
	}
}

// Cancel interrupts the turn. When it returns, no OnDelta of this turn is running and none will start; the
// answer itself is stopped asynchronously (use Wait to know it has finished). Calling it more than once, or
// after the turn is over, does nothing.
func (t *Turn) Cancel() {
	t.mu.Lock()
	t.cancelled = true
	t.mu.Unlock()
	t.cancel()
}

// Wait blocks until the turn is over (OnDone has returned) and returns its result.
func (t *Turn) Wait() (string, error) {
	<-t.done
	return t.text, t.err
}

// Done is closed when the turn is over.
func (t *Turn) Done() <-chan struct{} { return t.done }

// Interrupt stops the running turn, if any, and waits until it has finished. The person talked over the
// answer; whatever is speaking should stop now, and Interrupt is the point after which nothing of the old
// answer can arrive.
func (r *Responder) Interrupt() {
	r.mu.Lock()
	cur := r.cur
	r.mu.Unlock()
	if cur != nil {
		cur.Cancel()
		<-cur.done
	}
}

// Close interrupts the running turn, waits for it, and refuses further Asks. After Close returns the
// Responder has no goroutines. It can be called more than once.
func (r *Responder) Close() {
	r.mu.Lock()
	r.closed = true
	cur := r.cur
	r.mu.Unlock()
	if cur != nil {
		cur.Cancel()
		<-cur.done
	}
}

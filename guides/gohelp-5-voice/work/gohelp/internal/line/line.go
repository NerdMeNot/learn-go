// Package line is the phone line between a caller and gohelp: two one-way pipes of 20ms audio frames.
//
// It is a stand-in. In a real deployment this is where a LiveKit room (or any WebRTC or SIP link) would be,
// and it would carry the same frames. Here each pipe is a Go channel, which means nothing slows a frame down,
// reorders it or loses it, and nothing paces it either: the sender decides when a frame goes.
package line

import "sync"

// An End is one side of the line.
type End struct {
	In  <-chan []byte // what the other side sends
	out chan<- []byte

	mu     sync.Mutex
	hungUp bool
}

// New returns the two ends of a line. Closing an end ends what the other side reads.
func New() (caller, agent *End) {
	a, b := make(chan []byte, 8192), make(chan []byte, 8192)
	return &End{In: a, out: b}, &End{In: b, out: a}
}

// Write sends one frame. It does not wait: a line that is not read from holds 8,192 frames, which is
// nearly three minutes of sound. After Close it does nothing: a phone that has hung up sends no sound.
func (e *End) Write(frame []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.hungUp {
		e.out <- frame
	}
}

// Close hangs up this side.
func (e *End) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.hungUp = true
	close(e.out)
}

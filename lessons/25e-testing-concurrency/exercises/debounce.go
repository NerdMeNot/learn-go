package debounce

import "time"

// Debouncer calls f once, delay after the last of a burst of calls to Call. Calls that
// come while f is waiting push it back; Stop cancels a pending call.
type Debouncer struct {
	// TODO: the delay, f, a mutex, and the pending *time.Timer
}

func New(delay time.Duration, f func()) *Debouncer {
	panic("TODO: keep delay and f")
}

func (d *Debouncer) Call() {
	panic("TODO: stop any pending timer, then start time.AfterFunc(d.delay, d.f)")
}

func (d *Debouncer) Stop() {
	panic("TODO: stop the pending timer, if there is one")
}

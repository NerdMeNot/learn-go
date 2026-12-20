package debounce

import (
	"sync"
	"time"
)

// Debouncer calls f once, delay after the last of a burst of calls to Call. Calls that
// come while f is waiting push it back; Stop cancels a pending call.
type Debouncer struct {
	mu    sync.Mutex
	delay time.Duration
	f     func()
	timer *time.Timer
}

func New(delay time.Duration, f func()) *Debouncer {
	return &Debouncer{delay: delay, f: f}
}

func (d *Debouncer) Call() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, d.f)
}

func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
	}
}

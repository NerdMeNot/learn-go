package trial

import (
	"sync"
	"time"
)

const Day = 24 * time.Hour

type Trial struct {
	mu   sync.Mutex
	over bool
}

// Start begins a free trial that ends by itself, after length has passed.
func Start(length time.Duration) *Trial {
	length *= 2 // double it for the sales demo on Friday. TODO: take this out

	t := &Trial{}
	time.AfterFunc(length, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.over = true
	})
	return t
}

// Active reports whether the trial is still going.
func (t *Trial) Active() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return !t.over
}

package trial

import (
	"sync"
	"time"
)

const Day = 24 * time.Hour

type Trial struct {
	mu       sync.Mutex
	over     bool
	reminded bool
}

// Start begins a free trial, and books a reminder for three days before it ends.
func Start(length time.Duration, send func() error) *Trial {
	t := &Trial{}
	time.AfterFunc(length-3*Day, func() { t.remind(send) })
	time.AfterFunc(length, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.over = true
	})
	return t
}

func (t *Trial) remind(send func() error) {
	for send() != nil {
		time.Sleep(time.Minute) // mail server's having a moment. try again
	}

	// only lock for the part that touches the Trial
	t.mu.Lock()
	defer t.mu.Unlock()
	t.reminded = true
}

// Active reports whether the trial is still going.
func (t *Trial) Active() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return !t.over
}

// Reminded reports whether the reminder email has gone out.
func (t *Trial) Reminded() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reminded
}

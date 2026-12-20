package trial

import (
	"context"
	"sync"
	"time"
)

const Day = 24 * time.Hour

type Trial struct {
	mu   sync.Mutex
	over bool
}

// Start begins a free trial, and books a reminder for three days before it ends.
func Start(length time.Duration, remind func()) *Trial {
	t := &Trial{}
	time.AfterFunc(length-3*Day, remind)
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

// SendReminder gives the mail server ten seconds to take the email.
func SendReminder(ctx context.Context, send func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return send(ctx)
}

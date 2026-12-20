package trial

import (
	"context"
	"time"
)

const Day = 24 * time.Hour

// Clock is anything that can tell us the time, and call us back later.
type Clock interface {
	Now() time.Time
	AfterFunc(d time.Duration, f func())
}

type Trial struct {
	clock Clock
	ends  time.Time
}

func Start(clock Clock, length time.Duration, remind func()) *Trial {
	clock.AfterFunc(length-3*Day, remind) // email them three days before the end
	return &Trial{clock: clock, ends: clock.Now().Add(length)}
}

func (t *Trial) Active() bool {
	return t.clock.Now().Before(t.ends)
}

// SendReminder gives the mail server ten seconds to take the email.
func SendReminder(ctx context.Context, send func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return send(ctx)
}

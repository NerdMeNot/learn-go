package trial

import "time"

const Day = 24 * time.Hour

// Clock is anything that can tell us what time it is.
type Clock interface {
	Now() time.Time
}

type Trial struct {
	clock Clock
	ends  time.Time
}

func Start(clock Clock, length time.Duration, remind func()) *Trial {
	time.AfterFunc(length-3*Day, remind) // email them three days before the end
	return &Trial{clock: clock, ends: clock.Now().Add(length)}
}

func (t *Trial) Active() bool {
	return t.clock.Now().Before(t.ends)
}

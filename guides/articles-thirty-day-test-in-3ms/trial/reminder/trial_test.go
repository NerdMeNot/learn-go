package trial

import (
	"testing"
	"time"
)

// fakeClock says whatever time we tell it to.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func TestNoReminderOnDay10(t *testing.T) {
	clock := &fakeClock{}
	sent := false
	Start(clock, 30*Day, func() { sent = true })

	clock.Advance(10 * Day)
	if sent {
		t.Fatal("we nagged them on day 10")
	}
}

func TestReminderOnDay27(t *testing.T) {
	clock := &fakeClock{}
	sent := false
	Start(clock, 30*Day, func() { sent = true })

	clock.Advance(27 * Day)
	if !sent {
		t.Fatal("it's day 27 and nobody sent the reminder")
	}
}

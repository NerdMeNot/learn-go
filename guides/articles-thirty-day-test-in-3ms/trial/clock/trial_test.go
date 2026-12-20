package trial

import (
	"testing"
	"time"
)

// fakeClock says whatever time we tell it to.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func TestTrialExpires(t *testing.T) {
	clock := &fakeClock{}
	trial := Start(clock, 30*Day)

	clock.Advance(30*Day - time.Second)
	if !trial.Active() {
		t.Fatal("one second to go, and we've already kicked them out")
	}

	clock.Advance(time.Second)
	if trial.Active() {
		t.Fatal("it's been thirty days and they're still on the free trial")
	}
}

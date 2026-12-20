package trial

import "time"

// fakeClock says whatever time we tell it to, and keeps a list of
// things it has promised to do later.
type fakeClock struct {
	now    time.Time
	alarms []alarm
}

type alarm struct {
	at time.Time
	f  func()
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) AfterFunc(d time.Duration, f func()) {
	c.alarms = append(c.alarms, alarm{c.now.Add(d), f})
}

// Advance moves to now+d, ringing every alarm on the way, earliest first.
func (c *fakeClock) Advance(d time.Duration) {
	target := c.now.Add(d)
	for {
		next := -1
		for i, a := range c.alarms {
			if a.at.After(target) {
				continue
			}
			if next == -1 || a.at.Before(c.alarms[next].at) {
				next = i
			}
		}
		if next == -1 {
			c.now = target
			return
		}
		a := c.alarms[next]
		c.alarms = append(c.alarms[:next], c.alarms[next+1:]...)
		c.now = a.at
		a.f()
	}
}

package main

import (
	"sync"
	"time"
)

// Clock is the time the caches see. The scenarios move it by hand, so an hour of
// traffic takes seconds and every expiry happens at a known minute.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

var clock = &Clock{}

// Set moves the clock to hh:mm on the day of the story.
func (c *Clock) Set(hh, mm int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = time.Date(2026, 11, 30, hh, mm, 0, 0, time.UTC)
}

// Add moves the clock forward by d.
func (c *Clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// NowNano and Tick make Clock an otter.Clock, for the last version of the cache.
// A nil channel means otter runs no clean-up of its own on a timer.
func (c *Clock) NowNano() int64                      { return c.Now().UnixNano() }
func (c *Clock) Tick(time.Duration) <-chan time.Time { return nil }

// hhmm prints the clock as the scenarios label their lines.
func hhmm() string {
	if now := clock.Now(); now.Second() != 0 {
		return now.Format("15:04:05")
	}
	return clock.Now().Format("15:04")
}

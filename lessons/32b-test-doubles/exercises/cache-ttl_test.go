package cache

import (
	"testing"
	"time"
)

// fakeClock is a clock the test moves by hand.
type fakeClock struct{ t time.Time }

func (f *fakeClock) Now() time.Time          { return f.t }
func (f *fakeClock) Advance(d time.Duration) { f.t = f.t.Add(d) }

func newCache(t *testing.T) (*Cache, *fakeClock) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)}
	return New(time.Minute, clock.Now), clock
}

func TestGetBeforeExpiry(t *testing.T) {
	c, clock := newCache(t)
	c.Set("k", "v")
	clock.Advance(59 * time.Second)
	if got, ok := c.Get("k"); !ok || got != "v" {
		t.Errorf(`Get("k") after 59s = %q, %v; want "v", true`, got, ok)
	}
}

func TestGetAtExactExpiry(t *testing.T) {
	c, clock := newCache(t)
	c.Set("k", "v")
	clock.Advance(time.Minute)
	if got, ok := c.Get("k"); ok {
		t.Errorf(`Get("k") after exactly 1m = %q, true; want it expired`, got)
	}
}

func TestSetRestartsTTL(t *testing.T) {
	c, clock := newCache(t)
	c.Set("k", "old")
	clock.Advance(50 * time.Second)
	c.Set("k", "new")
	clock.Advance(50 * time.Second) // 100s after the first Set, 50s after the second
	if got, ok := c.Get("k"); !ok || got != "new" {
		t.Errorf(`Get("k") = %q, %v; want "new", true`, got, ok)
	}
}

func TestGetMissing(t *testing.T) {
	c, _ := newCache(t)
	if got, ok := c.Get("nope"); ok || got != "" {
		t.Errorf(`Get("nope") = %q, %v; want "", false`, got, ok)
	}
}

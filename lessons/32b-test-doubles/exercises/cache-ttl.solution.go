package cache

import "time"

type entry struct {
	value   string
	expires time.Time
}

// Cache keeps values for ttl. now is its clock: time.Now in a program, a fake in tests.
type Cache struct {
	ttl   time.Duration
	now   func() time.Time
	items map[string]entry
}

// New returns an empty Cache.
func New(ttl time.Duration, now func() time.Time) *Cache {
	return &Cache{ttl: ttl, now: now, items: map[string]entry{}}
}

// Set stores value under key until ttl from now. Setting a key again restarts its ttl.
func (c *Cache) Set(key, value string) {
	c.items[key] = entry{value: value, expires: c.now().Add(c.ttl)}
}

// Get returns the value and true, or "" and false when the key is missing or has expired.
// A value expires at exactly ttl: one set at 12:00 with a ttl of 1m is gone at 12:01:00.
func (c *Cache) Get(key string) (string, bool) {
	e, ok := c.items[key]
	if !ok || !c.now().Before(e.expires) {
		delete(c.items, key)
		return "", false
	}
	return e.value, true
}

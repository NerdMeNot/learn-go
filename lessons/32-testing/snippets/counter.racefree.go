package counter

import "sync"

// Counter counts hits. The mutex makes Hit safe to call from several goroutines.
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Hit() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

package counter

import "sync"

// Counter counts events by name. Many goroutines call Inc at the same time,
// so every access to the map must hold the mutex. Its zero value is ready
// to use: the map is made on the first Inc.
type Counter struct {
	mu     sync.Mutex
	counts map[string]int
}

// Inc adds one to name's count.
func (c *Counter) Inc(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = map[string]int{}
	}
	c.counts[name]++
}

// Get returns name's count, 0 if it was never counted.
func (c *Counter) Get(name string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[name]
}

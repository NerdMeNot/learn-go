package count

import (
	"sync"
	"sync/atomic"
)

type AtomicCounter struct{ n atomic.Int64 }

func (c *AtomicCounter) Inc() { c.n.Add(1) }

type MutexCounter struct {
	mu sync.Mutex
	n  int64
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

// CASCounter adds one with a compare-and-swap loop, the way a lock-free max works.
type CASCounter struct{ n atomic.Int64 }

func (c *CASCounter) Inc() {
	for {
		old := c.n.Load()
		if c.n.CompareAndSwap(old, old+1) {
			return
		}
	}
}

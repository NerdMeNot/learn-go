package stats

import "sync"

// Hits counts page views. It will be called from many request handlers at once,
// but Add forgets to take the lock.
type Hits struct {
	mu sync.Mutex
	n  int
}

func (h *Hits) Add() { h.n++ }

func (h *Hits) Get() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.n
}

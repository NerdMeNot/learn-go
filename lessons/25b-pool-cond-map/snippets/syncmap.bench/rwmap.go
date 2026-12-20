package cache

import "sync"

// RWMap is the usual alternative to sync.Map: a plain map and a read-write lock.
type RWMap struct {
	mu sync.RWMutex
	m  map[int]int
}

func NewRWMap() *RWMap { return &RWMap{m: map[int]int{}} }

func (r *RWMap) Load(k int) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.m[k]
	return v, ok
}

func (r *RWMap) Store(k, v int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[k] = v
}

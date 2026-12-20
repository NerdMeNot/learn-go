// A cache with nothing but the standard library: a map behind a mutex, and sync.Map.
package main

import (
	"fmt"
	"sync"
)

// Cache is a map that is safe to use from many goroutines.
type Cache[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{m: make(map[K]V)}
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[k]
	return v, ok
}

func (c *Cache[K, V]) Set(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[k] = v
}

func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}

func main() {
	c := NewCache[int, string]()
	for _, id := range requests {
		if v, ok := c.Get(id); ok {
			fmt.Printf("user %d: hit  %s\n", id, v)
			continue
		}
		v := loadUser(id)
		c.Set(id, v)
		fmt.Printf("user %d: miss %s\n", id, v)
	}
	fmt.Printf("loads: %d, entries: %d\n", loads, c.Len())

	// sync.Map does the same job without a type of your own; its values are `any`.
	var m sync.Map
	for _, id := range requests {
		m.LoadOrStore(id, fmt.Sprintf("user-%d", id))
	}
	n := 0
	m.Range(func(k, v any) bool { n++; return true })
	v, _ := m.Load(3)
	fmt.Printf("sync.Map: %d entries, user 3 is %s\n", n, v.(string))
}

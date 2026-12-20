package cache

import "weak"

// Cache remembers values only while something else still holds them.
type Cache[V any] struct {
	items map[string]weak.Pointer[V]
	load  func(key string) *V
}

func New[V any](load func(key string) *V) *Cache[V] {
	return &Cache[V]{items: map[string]weak.Pointer[V]{}, load: load}
}

// Get returns the cached value for key if it is still alive, and otherwise loads it and
// remembers it weakly.
func (c *Cache[V]) Get(key string) *V {
	if v := c.items[key].Value(); v != nil {
		return v
	}
	v := c.load(key)
	c.items[key] = weak.Make(v)
	return v
}

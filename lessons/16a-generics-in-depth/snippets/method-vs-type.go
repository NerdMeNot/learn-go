package main

import (
	"fmt"
	"strconv"
)

// K and V are on the type: every value in the cache has them, and every
// method shares them.
type Cache[K comparable, V any] struct {
	m map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] { return &Cache[K, V]{m: map[K]V{}} }

func (c *Cache[K, V]) Put(k K, v V) { c.m[k] = v }

// R is on the method: only this call needs it, and each call picks its own.
func (c *Cache[K, V]) GetAs[R any](k K, conv func(V) R) (R, bool) {
	v, ok := c.m[k]
	if !ok {
		var zero R
		return zero, false
	}
	return conv(v), true
}

func main() {
	c := NewCache[string, int]()
	c.Put("port", 8080)
	text, _ := c.GetAs("port", strconv.Itoa)
	kilo, _ := c.GetAs("port", func(v int) float64 { return float64(v) / 1000 })
	_, ok := c.GetAs("host", strconv.Itoa)
	fmt.Printf("%q %v %v\n", text, kilo, ok)
}

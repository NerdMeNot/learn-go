// The map-and-mutex cache from std/main.go, given a long run of requests over many keys.
package main

import (
	"fmt"
	"runtime"
	"sync"
)

type Cache[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]V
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

func main() {
	c := &Cache[uint64, []byte]{m: make(map[uint64][]byte)}
	keys := zipfKeys(4_000_000, 10_000_000) // 4 million requests over 10 million possible keys
	hits := 0
	for i, k := range keys {
		if _, ok := c.Get(k); ok {
			hits++
		} else {
			c.Set(k, make([]byte, 1024)) // a 1 KiB value per entry
		}
		if (i+1)%1_000_000 == 0 {
			runtime.GC()
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			fmt.Printf("after %d requests: %7d entries, heap %4d MiB, hit rate %.1f%%\n",
				i+1, len(c.m), ms.HeapAlloc>>20, 100*float64(hits)/float64(i+1))
		}
	}
}

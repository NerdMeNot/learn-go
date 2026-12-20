// hashicorp/golang-lru/v2: a fixed-size LRU cache, and the expirable LRU with a TTL.
package main

import (
	"fmt"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

func main() {
	// At most 2 entries; adding a third evicts the least recently used.
	c, err := lru.NewWithEvict[int, string](2, func(id int, v string) {
		fmt.Printf("         evicted user %d\n", id)
	})
	if err != nil {
		panic(err)
	}
	for _, id := range requests {
		if v, ok := c.Get(id); ok {
			fmt.Printf("user %d: hit  %s\n", id, v)
			continue
		}
		v := loadUser(id)
		c.Add(id, v)
		fmt.Printf("user %d: miss %s\n", id, v)
	}
	fmt.Printf("loads: %d, entries: %d, keys oldest first: %v\n", loads, c.Len(), c.Keys())

	// The expirable LRU: the same size bound, and each entry lives 50ms.
	e := expirable.NewLRU[int, string](2, nil, 50*time.Millisecond)
	e.Add(1, "user-1")
	_, ok := e.Get(1)
	fmt.Println("expirable, at once:", ok)
	time.Sleep(100 * time.Millisecond)
	_, ok = e.Get(1)
	fmt.Println("expirable, after 100ms:", ok)
}

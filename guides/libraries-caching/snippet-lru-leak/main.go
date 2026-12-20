// Every expirable.NewLRU with a TTL starts a goroutine that never stops.
package main

import (
	"fmt"
	"runtime"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

// handle stands in for a request handler that builds a small cache for its own use.
func handle(withTTL bool) {
	if withTTL {
		c := expirable.NewLRU[string, int](10, nil, time.Minute)
		c.Add("a", 1)
		return
	}
	c, _ := lru.New[string, int](10)
	c.Add("a", 1)
}

func main() {
	fmt.Println("goroutines at start:", runtime.NumGoroutine())
	for range 1000 {
		handle(false)
	}
	runtime.GC()
	fmt.Println("after 1000 lru.New:", runtime.NumGoroutine())
	for range 1000 {
		handle(true)
	}
	runtime.GC()
	time.Sleep(10 * time.Millisecond)
	fmt.Println("after 1000 expirable.NewLRU:", runtime.NumGoroutine())
}

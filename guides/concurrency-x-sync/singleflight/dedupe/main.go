// Ten goroutines ask for the same user at the same time. Without
// singleflight the slow lookup runs ten times; with it, once.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

var calls atomic.Int32

// lookup stands in for a slow database query or HTTP call.
func lookup(id string) (string, error) {
	calls.Add(1)
	time.Sleep(100 * time.Millisecond)
	return "user " + id, nil
}

func main() {
	// 1. Plain calls.
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { lookup("42") })
	}
	wg.Wait()
	fmt.Println("plain: 10 callers, lookups:", calls.Swap(0))

	// 2. Through a singleflight.Group, keyed by what is being looked up.
	var g singleflight.Group
	var shared atomic.Int32
	for range 10 {
		wg.Go(func() {
			v, err, s := g.Do("user:42", func() (any, error) {
				return lookup("42")
			})
			if err == nil && v.(string) == "user 42" && s {
				shared.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("singleflight: 10 callers, lookups:", calls.Swap(0), "shared results:", shared.Load())

	// 3. Different keys are not merged.
	for _, id := range []string{"1", "2", "1", "2"} {
		wg.Go(func() {
			g.Do("user:"+id, func() (any, error) { return lookup(id) })
		})
	}
	wg.Wait()
	fmt.Println("two keys, 4 callers, lookups:", calls.Swap(0))

	// 4. It is not a cache: once a call has returned, the next Do calls again.
	g.Do("user:42", func() (any, error) { return lookup("42") })
	g.Do("user:42", func() (any, error) { return lookup("42") })
	fmt.Println("one after the other, lookups:", calls.Load())
}

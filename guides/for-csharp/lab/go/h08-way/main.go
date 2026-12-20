package main

import (
	"fmt"
	"sync"
)

// The Go way: a mutex around the shared int (lock in C#). sync/atomic's
// atomic.Int64 is the Interlocked equivalent.
func main() {
	count := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 10_000_000 {
				mu.Lock()
				count++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("count =", count)
}

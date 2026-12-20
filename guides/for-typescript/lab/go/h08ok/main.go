// The Go way: an atomic counter (or a mutex, or one goroutine that owns the count).
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var count atomic.Int64
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100_000 {
				count.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println(count.Load())
}

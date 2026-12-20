package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var hits int64 // a plain int64: only the calls below make its accesses atomic

func main() {
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				atomic.AddInt64(&hits, 1)
			}
		})
	}
	fmt.Println("hits so far:", hits) // one plain read, and the program has a race
	wg.Wait()
	fmt.Println("hits:", atomic.LoadInt64(&hits))
}

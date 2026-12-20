package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

func main() {
	runtime.GOMAXPROCS(1)

	var counter atomic.Int64 // each Add is one indivisible step
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 100_000_000 {
				counter.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("counter:", counter.Load())
}

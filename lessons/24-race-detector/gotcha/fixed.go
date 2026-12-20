package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var (
		total atomic.Int64
		wg    sync.WaitGroup
	)
	// Four goroutines each add 1 to one shared total, 100,000 times.
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100_000 {
				total.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("total:", total.Load())
}

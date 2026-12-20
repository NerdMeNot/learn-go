package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var visitors atomic.Int64
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100_000 {
				visitors.Add(1) // read, add and write in one step
			}
		})
	}
	wg.Wait()
	fmt.Println("visitors:", visitors.Load())
}

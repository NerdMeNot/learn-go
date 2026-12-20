package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var wg sync.WaitGroup
	var finished atomic.Int32
	for range 3 {
		go func() {
			wg.Add(1) // too late: Wait may already have seen a zero counter
			defer wg.Done()
			finished.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println("finished when Wait returned:", finished.Load())
}

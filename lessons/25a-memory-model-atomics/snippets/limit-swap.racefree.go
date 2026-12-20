package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var used, letIn atomic.Int64

func allow() bool {
	for {
		n := used.Load()
		if n >= 100 {
			return false
		}
		if used.CompareAndSwap(n, n+1) { // only if it is still n
			return true
		}
	}
}

func main() {
	used.Store(99) // one place left out of 100
	var wg sync.WaitGroup
	for range 2 { // two requests arrive
		wg.Go(func() {
			if allow() {
				letIn.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("used:", used.Load(), "of 100, let in:", letIn.Load())
}

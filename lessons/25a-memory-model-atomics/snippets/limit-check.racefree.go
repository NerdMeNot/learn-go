package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var used atomic.Int64
	used.Store(99) // one place left out of 100

	var bothLooked, done sync.WaitGroup
	bothLooked.Add(2)
	for range 2 { // two requests arrive
		done.Go(func() {
			if used.Load() < 100 { // look
				bothLooked.Done()
				bothLooked.Wait() // make sure the other one has looked too
				used.Add(1)       // take
			}
		})
	}
	done.Wait()
	fmt.Println("used:", used.Load(), "of 100")
}

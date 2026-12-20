package main

import (
	"fmt"
	"runtime/pprof"
	"sync"
	"time"
)

func yes(ok bool) string {
	if ok {
		return "yes"
	}
	return "no"
}

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	mu.Lock()
	wg.Go(func() {
		mu.Lock() // waits about 50ms for main to unlock
		mu.Unlock()
	})
	time.Sleep(50 * time.Millisecond)
	mu.Unlock()
	wg.Wait()

	// Later, an operator asks for the contention profiles.
	fmt.Println("mutex profile has samples:", yes(pprof.Lookup("mutex").Count() > 0))
	fmt.Println("block profile has samples:", yes(pprof.Lookup("block").Count() > 0))
}

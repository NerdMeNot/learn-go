package main

import (
	"fmt"
	"runtime"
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
	// Both profiles are off until a rate is set. 1 records every event, fine for a demo; a
	// server would sample, say SetMutexProfileFraction(100) and SetBlockProfileRate(10_000).
	runtime.SetMutexProfileFraction(1)
	runtime.SetBlockProfileRate(1)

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

	fmt.Println("mutex profile has samples:", yes(pprof.Lookup("mutex").Count() > 0))
	fmt.Println("block profile has samples:", yes(pprof.Lookup("block").Count() > 0))
}

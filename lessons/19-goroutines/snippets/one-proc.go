package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1) // one thread runs Go code at a time

	start := time.Now()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			time.Sleep(100 * time.Millisecond) // waiting, not computing
		})
	}
	wg.Wait()
	fmt.Println("4 sleeps of 100ms took under 200ms:", time.Since(start) < 200*time.Millisecond)
}

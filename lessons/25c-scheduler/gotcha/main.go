package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(1) // one thread runs Go code at a time, so no two goroutines overlap?

	counter := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 100_000_000 {
				counter++
			}
		})
	}
	wg.Wait()
	fmt.Println("counter:", counter)
}

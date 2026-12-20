package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	const n = 100_000
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	release := make(chan struct{}) // closed at the end: lets every goroutine return
	var started, wg sync.WaitGroup
	started.Add(n)
	for range n {
		wg.Go(func() {
			started.Done()
			<-release // wait here, alive, until release is closed
		})
	}
	started.Wait()

	runtime.ReadMemStats(&after)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
	fmt.Println("stack bytes each:", (after.StackInuse-before.StackInuse)/n)

	close(release)
	wg.Wait()
	fmt.Println("goroutines after they return:", runtime.NumGoroutine())
}

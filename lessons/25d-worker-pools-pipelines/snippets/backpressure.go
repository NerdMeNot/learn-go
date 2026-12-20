package main

import (
	"fmt"
	"runtime"
	"sync"
)

const items = 100_000

func mib(b uint64) uint64 { return b >> 20 }

func report(label string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("%-28s goroutines: %6d   stacks: %4d MiB\n", label, runtime.NumGoroutine(), mib(m.StackInuse))
}

func main() {
	// Unbounded: a goroutine per item, all waiting on a consumer that is
	// slower than the producer (here, one that has not started yet).
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for i := range items {
		wg.Go(func() {
			<-gate
			_ = i * i
		})
	}
	report("a goroutine per item:")
	close(gate)
	wg.Wait()
	runtime.GC()

	// Bounded: eight workers and a buffer of 16. The producer waits instead.
	jobs := make(chan int, 16)
	most := 0
	for range 8 {
		wg.Go(func() {
			for i := range jobs {
				_ = i * i
			}
		})
	}
	for i := range items {
		jobs <- i // blocks while the buffer is full: that is the backpressure
		if i == items/2 {
			most = runtime.NumGoroutine()
		}
	}
	close(jobs)
	wg.Wait()
	fmt.Printf("%-28s goroutines: %6d\n", "8 workers, buffer of 16:", most)
	report("after:")
}

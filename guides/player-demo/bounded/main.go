// Eight workers take pages from a channel. The last page is slow, so the program waits.
package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	pages   = 3000
	workers = 8
)

func fetch(n int) {
	if n == pages {
		time.Sleep(3 * time.Second) // one page answers slowly
		return
	}
	time.Sleep(3 * time.Millisecond)
}

// gauge prints a reading for the session player; it prints nothing unless GAUGES=1.
func gauge(name string, value int64) {
	if os.Getenv("GAUGES") == "1" {
		fmt.Printf("##gauge %s=%d\n", name, value)
	}
}

func sample(stop <-chan struct{}, done *atomic.Int64) {
	for {
		gauge("goroutines", int64(runtime.NumGoroutine()))
		gauge("fetched", done.Load())
		select {
		case <-stop:
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func main() {
	jobs := make(chan int)
	var wg sync.WaitGroup
	var done atomic.Int64
	stop := make(chan struct{})
	go sample(stop, &done)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				fetch(n)
				if d := done.Add(1); d%500 == 0 {
					fmt.Printf("fetched %d\n", d)
				}
			}
		}()
	}
	for i := 1; i <= pages; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	close(stop)
	fmt.Printf("all %d pages fetched by %d workers\n", pages, workers)
}

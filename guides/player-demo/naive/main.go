// A goroutine per page. It starts them all, then checks how many are alive.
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
	pages = 3000
	limit = 2000 // the most goroutines this pretend host will let the crawler keep
)

func fetch(n int) {
	time.Sleep(5 * time.Second)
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
	var wg sync.WaitGroup
	var done atomic.Int64
	stop := make(chan struct{})
	go sample(stop, &done)
	for i := 1; i <= pages; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fetch(i)
			done.Add(1)
		}()
		if i%500 == 0 {
			fmt.Printf("started %d fetches\n", i)
		}
		time.Sleep(time.Millisecond)
	}
	n := runtime.NumGoroutine()
	fmt.Printf("%d goroutines are running\n", n)
	if n > limit {
		fmt.Fprintf(os.Stderr, "error: %d goroutines, the limit is %d\n", n, limit)
		os.Exit(1)
	}
	wg.Wait()
	close(stop)
}

package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// startTicker starts a goroutine and returns at once. Nobody owns the
// goroutine: nothing can stop it, and nothing waits for it.
func startTicker() {
	go func() {
		for {
			time.Sleep(10 * time.Millisecond) // a heartbeat, a metrics flush...
		}
	}()
}

// runTicker owns its goroutines: it blocks until ctx is done, then waits for
// every goroutine it started before it returns.
func runTicker(ctx context.Context) error {
	var wg sync.WaitGroup
	defer wg.Wait()
	for range 3 {
		wg.Go(func() {
			t := time.NewTicker(10 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-t.C:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	<-ctx.Done()
	return ctx.Err()
}

func main() {
	before := runtime.NumGoroutine()
	startTicker()
	fmt.Println("goroutines startTicker left running:", runtime.NumGoroutine()-before)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	before = runtime.NumGoroutine()
	err := runTicker(ctx)
	fmt.Println("runTicker returned:", err)
	fmt.Println("goroutines runTicker left running:", runtime.NumGoroutine()-before)
}

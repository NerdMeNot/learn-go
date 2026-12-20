package main

import (
	"context"
	"fmt"
	"runtime"
)

// watch starts a goroutine that handles events until ctx is cancelled.
func watch(ctx context.Context, events <-chan string) {
	go func() {
		for {
			select {
			case <-events:
			case <-ctx.Done():
				return
			}
		}
	}()
}

func main() {
	// A leak check, as a test would write it: count, run, stop, count again.
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	watch(ctx, make(chan string))
	cancel() // the watcher returns on ctx.Done(): nothing leaks
	fmt.Println("leaked goroutines:", runtime.NumGoroutine()-before)
}

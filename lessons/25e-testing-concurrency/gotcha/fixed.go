package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// watch starts a goroutine that handles events until ctx is cancelled, and returns a
// channel that is closed when the goroutine has finished.
func watch(ctx context.Context, events <-chan string) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-events:
			case <-ctx.Done():
				return
			}
		}
	}()
	return done
}

// settled waits up to a second for the goroutine count to fall to want: a goroutine
// that has closed its done channel may need a moment more to exit.
func settled(want int) int {
	n := runtime.NumGoroutine()
	for i := 0; i < 100 && n > want; i++ {
		time.Sleep(10 * time.Millisecond)
		n = runtime.NumGoroutine()
	}
	return n
}

func main() {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	done := watch(ctx, make(chan string))
	cancel()
	<-done // the goroutine has finished its work
	fmt.Println("leaked goroutines:", settled(before)-before)
}

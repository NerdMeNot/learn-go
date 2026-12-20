package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// load sends photo numbers 1, 2, 3, ... until ctx is cancelled.
func load(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for photo := 1; ; photo++ {
			select {
			case out <- photo:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// shrink turns each number from in into a thumbnail name.
func shrink(ctx context.Context, in <-chan int) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for photo := range in {
			select {
			case out <- fmt.Sprintf("small-%d.jpg", photo):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	small := shrink(ctx, load(ctx))

	for range 3 {
		fmt.Println(<-small)
	}
	fmt.Println("goroutines:", runtime.NumGoroutine())

	cancel()                          // we have enough
	time.Sleep(10 * time.Millisecond) // give the stages a moment to leave
	fmt.Println("goroutines after cancel:", runtime.NumGoroutine())
}

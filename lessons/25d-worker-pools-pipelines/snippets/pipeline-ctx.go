package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// numbers sends 1, 2, 3, ... until ctx is cancelled.
func numbers(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; ; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// stage applies f to every value, until in is closed or ctx is cancelled.
func stage[In, Out any](ctx context.Context, in <-chan In, f func(In) Out) <-chan Out {
	out := make(chan Out)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- f(v):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	squares := stage(ctx, numbers(ctx), func(n int) int { return n * n })
	labels := stage(ctx, squares, func(n int) string { return fmt.Sprint("sq=", n) })

	for range 3 {
		fmt.Println(<-labels)
	}
	fmt.Println("goroutines while the pipeline runs:", runtime.NumGoroutine())

	cancel() // the consumer has enough: every stage sees ctx.Done and returns
	for runtime.NumGoroutine() > 1 {
		time.Sleep(time.Millisecond)
	}
	fmt.Println("goroutines after cancel:", runtime.NumGoroutine())
	_, open := <-labels
	fmt.Println("last stage's channel still open:", open)
}

package main

import (
	"context"
	"fmt"
	"iter"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Map calls f on each value of in, at most n calls at a time, and yields the
// results in the order of in. Every goroutine it starts has returned before
// the loop over it ends: at the end of in, on a break, and when ctx is done.
func Map[T, U any](ctx context.Context, n int, in iter.Seq[T], f func(context.Context, T) (U, error)) iter.Seq2[U, error] {
	return func(yield func(U, error) bool) {
		type result struct {
			val U
			err error
		}
		ctx, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		defer func() {
			cancel()  // tell the calls and the feeder to stop...
			wg.Wait() // ...and wait for them: nothing outlives the loop
		}()

		// One channel per call, oldest first. Its capacity is n-1, and the
		// consumer holds one more: at most n calls are outstanding.
		pending := make(chan chan result, n-1)

		wg.Go(func() { // the feeder: reads in, starts the calls
			defer close(pending)
			for v := range in {
				done := make(chan result, 1) // room for the one send: it never blocks
				select {
				case pending <- done: // waits while n calls are outstanding
				case <-ctx.Done():
					return
				}
				wg.Go(func() {
					val, err := f(ctx, v)
					done <- result{val, err}
				})
			}
		})

		for done := range pending { // in the order the calls were started
			r := <-done
			if !yield(r.val, r.err) {
				return
			}
		}
	}
}

func main() {
	var running, most, started atomic.Int32
	slowSquare := func(ctx context.Context, x int) (int, error) {
		started.Add(1)
		now := running.Add(1)
		defer running.Add(-1)
		for m := most.Load(); now > m && !most.CompareAndSwap(m, now); m = most.Load() {
		}
		pause := 10 * time.Millisecond
		if x == 1 {
			pause = 80 * time.Millisecond // the first call is the slowest
		}
		select {
		case <-time.After(pause):
			return x * x, nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}

	for sq, err := range Map(context.Background(), 3, slices.Values([]int{1, 2, 3, 4, 5, 6, 7, 8}), slowSquare) {
		if sq == 1 {
			fmt.Println("calls started when the first result came back:", started.Load())
		}
		fmt.Println(sq, err)
	}
	fmt.Println("calls at once, at most:", most.Load())
}

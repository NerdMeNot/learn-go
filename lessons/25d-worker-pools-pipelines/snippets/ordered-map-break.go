package main

import (
	"context"
	"fmt"
	"iter"
	"runtime"
	"sync"
	"time"
)

// Map is the ordered, bounded map from the snippet above, unchanged.
func Map[T, U any](ctx context.Context, n int, in iter.Seq[T], f func(context.Context, T) (U, error)) iter.Seq2[U, error] {
	return func(yield func(U, error) bool) {
		type result struct {
			val U
			err error
		}
		ctx, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		defer func() {
			cancel()
			wg.Wait()
		}()
		pending := make(chan chan result, n-1)
		wg.Go(func() {
			defer close(pending)
			for v := range in {
				done := make(chan result, 1)
				select {
				case pending <- done:
				case <-ctx.Done():
					return
				}
				wg.Go(func() {
					val, err := f(ctx, v)
					done <- result{val, err}
				})
			}
		})
		for done := range pending {
			r := <-done
			if !yield(r.val, r.err) {
				return
			}
		}
	}
}

// naturals yields 1, 2, 3, ... for ever, and says when it is told to stop.
func naturals(yield func(int) bool) {
	for i := 1; ; i++ {
		if !yield(i) {
			fmt.Println("source: told to stop")
			return
		}
	}
}

func fetch(ctx context.Context, id int) (string, error) {
	select {
	case <-time.After(time.Duration(id) * time.Millisecond):
		return fmt.Sprint("page ", id), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for page, err := range Map(context.Background(), 4, naturals, fetch) {
		fmt.Println(page, err)
		if page == "page 3" {
			break // stop an endless source early
		}
	}
	fmt.Println("goroutines after:", runtime.NumGoroutine())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	slow := func(ctx context.Context, id int) (string, error) { return fetch(ctx, id*100) }
	for page, err := range Map(ctx, 2, naturals, slow) {
		fmt.Printf("%q, %v\n", page, err)
		if err != nil {
			break
		}
	}
	fmt.Println("goroutines after the timeout:", runtime.NumGoroutine())
}

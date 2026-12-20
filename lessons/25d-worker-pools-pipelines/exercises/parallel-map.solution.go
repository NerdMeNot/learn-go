package parallel

import (
	"context"
	"sync"
)

// Map calls f on every item, at most n calls at a time (n < 1 counts as 1),
// and returns the results in the order of the items. The first error any
// call returns cancels the context the other calls were given, and Map
// returns that error once every call it started has returned. A ctx that is
// already done makes Map return ctx.Err() without calling f. No items give
// an empty, non-nil slice.
func Map[T, U any](ctx context.Context, n int, items []T, f func(context.Context, T) (U, error)) ([]U, error) {
	n = max(n, 1)
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	out := make([]U, len(items))
	slots := make(chan struct{}, n)
	var wg sync.WaitGroup
	var once sync.Once
	var first error

	for i, item := range items {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break // a call failed, or the caller gave up: start no more
		}
		wg.Go(func() {
			defer func() { <-slots }()
			v, err := f(ctx, item)
			if err != nil {
				once.Do(func() { first = err; cancel(err) })
				return
			}
			out[i] = v
		})
	}
	wg.Wait()
	if first != nil {
		return nil, first
	}
	if err := ctx.Err(); err != nil {
		return nil, context.Cause(ctx)
	}
	return out, nil
}

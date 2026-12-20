package parallel

import "context"

// Map calls f on every item, at most n calls at a time (n < 1 counts as 1),
// and returns the results in the order of the items. The first error any
// call returns cancels the context the other calls were given, and Map
// returns that error once every call it started has returned. A ctx that is
// already done makes Map return ctx.Err() without calling f. No items give
// an empty, non-nil slice.
func Map[T, U any](ctx context.Context, n int, items []T, f func(context.Context, T) (U, error)) ([]U, error) {
	panic("TODO: a slots channel of size n, one goroutine per item writing out[i], and context.WithCancelCause for the first error")
}

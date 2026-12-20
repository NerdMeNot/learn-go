package window

import "iter"

// Window returns an iterator over every run of n consecutive values in seq:
// Window([1 2 3 4], 2) gives [1 2], [2 3], [3 4]. Each slice it yields must be
// the caller's to keep: later windows must not change it. n < 1 gives nothing.
func Window[T any](seq iter.Seq[T], n int) iter.Seq[[]T] {
	panic("TODO: keep the last n values, and yield a fresh copy each time")
}

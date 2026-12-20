package window

import (
	"iter"
	"slices"
)

// Window returns an iterator over every run of n consecutive values in seq:
// Window([1 2 3 4], 2) gives [1 2], [2 3], [3 4]. Each slice it yields must be
// the caller's to keep: later windows must not change it. n < 1 gives nothing.
func Window[T any](seq iter.Seq[T], n int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		if n < 1 {
			return
		}
		var last []T
		for v := range seq {
			last = append(last, v)
			if len(last) > n {
				last = last[1:]
			}
			if len(last) == n && !yield(slices.Clone(last)) {
				return
			}
		}
	}
}

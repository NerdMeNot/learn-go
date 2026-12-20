package take

import "iter"

// Take returns an iterator over the first n values of seq (fewer if seq is
// shorter). It must not ask seq for more values than it hands out, and it
// must stop as soon as the loop using it stops.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return // do not start seq at all
		}
		seen := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			seen++
			if seen == n {
				return // stop before seq produces a value nobody wants
			}
		}
	}
}

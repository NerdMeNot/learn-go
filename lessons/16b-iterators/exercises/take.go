package take

import "iter"

// Take returns an iterator over the first n values of seq (fewer if seq is
// shorter). It must not ask seq for more values than it hands out, and it
// must stop as soon as the loop using it stops.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	panic("TODO: return a func(yield func(T) bool) that ranges over seq and counts")
}

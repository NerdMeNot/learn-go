package generic

// Filter returns the items of xs for which keep returns true, in order.
// It works for a slice of any type. Filtering nothing, or keeping nothing,
// gives an empty slice, never nil, so callers can print it as [] and append to it.
func Filter[T any](xs []T, keep func(T) bool) []T {
	out := []T{}
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

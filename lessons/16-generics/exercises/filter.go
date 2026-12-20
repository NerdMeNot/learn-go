package generic

// Filter returns the items of xs for which keep returns true, in order.
// It works for a slice of any type. Filtering nothing, or keeping nothing,
// gives an empty slice, never nil, so callers can print it as [] and append to it.
func Filter[T any](xs []T, keep func(T) bool) []T {
	panic("TODO: make an empty []T, append each x where keep(x) is true, return it")
}

package pmap

// Map calls f on every item and returns the results in the items' order. The calls run
// in parallel, but never more of them at once than runtime.GOMAXPROCS(0).
func Map[T, R any](items []T, f func(T) R) []R {
	panic("TODO: start at most runtime.GOMAXPROCS(0) workers; each writes out[i] for the indexes it takes")
}

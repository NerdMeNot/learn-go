package mapall

// MapAll calls f on every item, each call in its own goroutine, and returns the
// results in the same order as items. It returns only after every call has
// finished. For no items it returns an empty, non-nil slice.
func MapAll(items []string, f func(string) string) []string {
	panic("TODO: make the result slice first; each goroutine writes only its own index")
}

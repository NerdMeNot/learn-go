package mapall

import "sync"

// MapAll calls f on every item, each call in its own goroutine, and returns the
// results in the same order as items. It returns only after every call has
// finished. For no items it returns an empty, non-nil slice.
func MapAll(items []string, f func(string) string) []string {
	out := make([]string, len(items))
	var wg sync.WaitGroup
	for i, item := range items {
		wg.Go(func() {
			out[i] = f(item)
		})
	}
	wg.Wait()
	return out
}

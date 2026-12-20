package tags

import "unique"

// Count counts how often each value appears, keyed by its interned handle, so the map's
// keys share one copy of each distinct string however many times it was read.
func Count(values []string) map[unique.Handle[string]]int {
	counts := make(map[unique.Handle[string]]int)
	for _, v := range values {
		counts[unique.Make(v)]++
	}
	return counts
}

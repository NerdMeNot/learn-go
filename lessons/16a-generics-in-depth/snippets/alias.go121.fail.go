package main

import (
	"cmp"
	"fmt"
	"slices"
)

// Set is a generic alias: Set[string] IS map[string]struct{}, not a new type.
type Set[T comparable] = map[T]struct{}

// Sorted takes a Set[T], and so any map[T]struct{}.
func Sorted[T cmp.Ordered](s Set[T]) []T {
	out := make([]T, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func main() {
	langs := Set[string]{"go": {}, "rust": {}}
	plain := map[string]struct{}{"c": {}}

	plain = langs // no conversion: the two are the same type
	fmt.Printf("type: %T\n", langs)
	fmt.Println("sorted:", Sorted(plain))
}

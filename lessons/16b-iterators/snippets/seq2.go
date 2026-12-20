package main

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"slices"
)

// SortedByKey returns an iterator over m's entries in key order.
func SortedByKey[K cmp.Ordered, V any](m map[K]V) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if !yield(k, m[k]) {
				return
			}
		}
	}
}

func main() {
	stock := map[string]int{"pears": 4, "apples": 7, "figs": 0, "kiwis": 12}
	for fruit, n := range SortedByKey(stock) {
		fmt.Printf("%-7s %2d\n", fruit, n)
	}
}

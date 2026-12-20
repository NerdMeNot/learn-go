// What's running low in the cupboard?
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// filter yields the values of seq that keep says yes to.
func filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func main() {
	stock := map[string]int{"tea": 1, "coffee": 0, "sugar": 12, "milk": 1, "rice": 7}

	// maps.Keys gives an iterator. slices.Sorted collects it into a slice.
	names := slices.Sorted(maps.Keys(stock))
	fmt.Println("all:", names)

	low := filter(slices.Values(names), func(name string) bool {
		fmt.Println("  checking", name)
		return stock[name] < 2
	})
	fmt.Println("made the filter, nothing checked yet")

	for name := range low {
		fmt.Println("first one that's low:", name)
		break
	}

	fmt.Println("collecting them all:")
	fmt.Println("low:", slices.Collect(low))
}

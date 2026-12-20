package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{"ana": 31, "bo": 27, "cy": 45}

	names := slices.Sorted(maps.Keys(ages)) // keys come in random order: sort them
	fmt.Println("names:", names)

	years := slices.Sorted(maps.Values(ages))
	fmt.Println("ages: ", years)

	older := maps.Collect(func(yield func(string, int) bool) { // a map from any Seq2
		for name, age := range maps.All(ages) {
			if !yield(name, age+1) {
				return
			}
		}
	})
	fmt.Println("a year later:", older["ana"], older["bo"], older["cy"])

	maps.Insert(ages, maps.All(map[string]int{"di": 19}))
	fmt.Println("after Insert:", len(ages), "people")
}

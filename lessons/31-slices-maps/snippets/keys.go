package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	shifts := map[string]int{"cy": 1, "ana": 3, "bo": 5}

	names := slices.Sorted(maps.Keys(shifts))
	for _, name := range names {
		fmt.Println(name, shifts[name])
	}
	fmt.Println("shift counts:", slices.Sorted(maps.Values(shifts)))

	anyOrder := slices.Collect(maps.Keys(shifts)) // a slice, in the map's random order
	fmt.Println("collected", len(anyOrder), "names")
}

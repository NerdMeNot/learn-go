package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	shifts := map[string]int{"cy": 0, "ana": 3, "bo": 5}

	working := maps.Clone(shifts) // a copy of the map
	maps.DeleteFunc(working, func(name string, n int) bool { return n == 0 })
	fmt.Println("working:", slices.Sorted(maps.Keys(working)))
	fmt.Println("same as before?", maps.Equal(shifts, working))

	changes := map[string]int{"di": 2, "bo": 4}
	maps.Copy(working, changes)         // adds di, overwrites bo
	fmt.Println("after Copy:", working) // fmt prints a map sorted by key

	names := []string{"di", "bo", "ana"}
	sorted := slices.Sorted(slices.Values(names)) // slices.Values: an iterator over a slice
	fmt.Println("sorted copy:", sorted, "original:", names)
}

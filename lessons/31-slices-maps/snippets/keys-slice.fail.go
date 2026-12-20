package main

import (
	"fmt"
	"maps"
	"sort"
)

func main() {
	shifts := map[string]int{"cy": 1, "ana": 3, "bo": 5}
	names := maps.Keys(shifts)
	sort.Strings(names) // an older way to sort a slice of strings
	fmt.Println(names, len(names))
}

// A blog post's tags before and after an edit: what was added, what was removed,
// and the same "added" question answered with nothing but a map.
package main

import (
	"fmt"
	"maps"
	"slices"

	mapset "github.com/deckarep/golang-set/v3"
)

// addedWithMap answers "which tags are new?" without a library.
func addedWithMap(before, after []string) []string {
	had := map[string]struct{}{}
	for _, t := range before {
		had[t] = struct{}{}
	}
	added := map[string]struct{}{}
	for _, t := range after {
		if _, ok := had[t]; !ok {
			added[t] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(added))
}

func main() {
	before := mapset.NewSet("go", "sets", "maps", "draft")
	after := mapset.NewSet("go", "sets", "generics", "maps")

	fmt.Println("added:    ", mapset.Sorted(after.Difference(before)))
	fmt.Println("removed:  ", mapset.Sorted(before.Difference(after)))
	fmt.Println("unchanged:", mapset.Sorted(before.Intersect(after)))
	fmt.Println("all:      ", mapset.Sorted(before.Union(after)))

	// Add says whether the value was new, so counting first sightings needs no extra lookup.
	seen := mapset.NewSet[string]()
	dupes := 0
	for _, email := range []string{"ada@example.com", "bo@example.com", "ada@example.com"} {
		if !seen.Add(email) {
			dupes++
		}
	}
	fmt.Println("\nsigned up:", seen.Cardinality(), "different people,", dupes, "duplicate")

	fmt.Println("\nthe same 'added' with a plain map:", addedWithMap(
		[]string{"go", "sets", "maps", "draft"},
		[]string{"go", "sets", "generics", "maps"},
	))
}

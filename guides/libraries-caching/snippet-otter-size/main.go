// What otter does with MaximumSize, and without it.
package main

import (
	"fmt"

	"github.com/maypok86/otter/v2"
)

func main() {
	// No MaximumSize: "By default, cache instances created using Options will not
	// perform any type of eviction."
	unbounded := otter.Must(&otter.Options[int, int]{})
	for i := range 100_000 {
		unbounded.Set(i, i)
	}
	fmt.Println("no MaximumSize, 100000 sets:", unbounded.EstimatedSize(), "entries")

	// MaximumSize 100, filled with keys that are each used five times, then one new key.
	c := otter.Must(&otter.Options[int, int]{MaximumSize: 100})
	for range 5 {
		for id := range 100 {
			if _, ok := c.GetIfPresent(id); !ok {
				c.Set(id, id)
			}
		}
	}
	c.Set(1000, 1000)
	_, found := c.GetIfPresent(1000)
	fmt.Println("new key, at once:", found, "- entries:", c.EstimatedSize())
	c.CleanUp()
	_, found = c.GetIfPresent(1000)
	fmt.Println("new key, after CleanUp:", found, "- entries:", c.EstimatedSize())
}

// Three things ristretto's Set does that a map's assignment does not.
package main

import (
	"fmt"

	"github.com/dgraph-io/ristretto/v2"
)

func newCache(maxCost int64, ignoreInternalCost bool) *ristretto.Cache[int, string] {
	c, err := ristretto.NewCache(&ristretto.Config[int, string]{
		NumCounters:        10 * maxCost,
		MaxCost:            maxCost,
		BufferItems:        64,
		IgnoreInternalCost: ignoreInternalCost,
		Metrics:            true,
	})
	if err != nil {
		panic(err)
	}
	return c
}

func main() {
	// 1. Set is asynchronous: it puts the item in a buffer and returns.
	c := newCache(100, true)
	ok := c.Set(1, "user-1", 1)
	_, found := c.Get(1)
	fmt.Printf("1. Set returned %v; Get at once found it: %v\n", ok, found)
	c.Wait()
	_, found = c.Get(1)
	fmt.Printf("   after Wait, Get found it: %v\n", found)
	c.Close()

	// 2. MaxCost 100 and a cost of 1 per entry, but IgnoreInternalCost left at false.
	c = newCache(100, false)
	for id := range 100 {
		c.Set(id, fmt.Sprintf("user-%d", id), 1)
	}
	c.Wait()
	held := 0
	for id := range 100 {
		if _, ok := c.Get(id); ok {
			held++
		}
	}
	fmt.Printf("2. 100 entries of cost 1 in MaxCost 100, IgnoreInternalCost false: %d kept\n", held)
	c.Close()

	// 3. Many Sets in a row, with no Wait between them: the buffer fills and Sets are dropped.
	c = newCache(100_000, true)
	accepted := 0
	for id := range 100_000 {
		if c.Set(id, "user", 1) {
			accepted++
		}
	}
	c.Wait()
	fmt.Printf("3. 100000 Sets into room for 100000: %d returned true, %d entries kept, %d dropped\n",
		accepted, c.Metrics.KeysAdded(), c.Metrics.SetsDropped())
	c.Close()
}

// dgraph-io/ristretto/v2: a concurrent cache with TinyLFU admission and cost-based eviction.
package main

import (
	"fmt"

	"github.com/dgraph-io/ristretto/v2"
)

func main() {
	c, err := ristretto.NewCache(&ristretto.Config[int, string]{
		NumCounters:        20,   // keys to track the frequency of: ~10x the entries
		MaxCost:            2,    // capacity, in the units of the cost passed to Set
		BufferItems:        64,   // the README's recommended value
		IgnoreInternalCost: true, // the cost is a count of entries, not bytes
		Metrics:            true,
	})
	if err != nil {
		panic(err)
	}
	defer c.Close()

	for _, id := range requests {
		if v, ok := c.Get(id); ok {
			fmt.Printf("user %d: hit  %s\n", id, v)
			continue
		}
		v := loadUser(id)
		c.Set(id, v, 1)
		c.Wait() // let the Set through the buffers before the next Get
		fmt.Printf("user %d: miss %s\n", id, v)
	}
	fmt.Printf("loads: %d, sets dropped: %d, sets rejected: %d, keys evicted: %d\n",
		loads, c.Metrics.SetsDropped(), c.Metrics.SetsRejected(), c.Metrics.KeysEvicted())
}

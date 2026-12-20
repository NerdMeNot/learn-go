// maypok86/otter/v2: a size-bounded cache (W-TinyLFU) with expiry, loading and stats.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/maypok86/otter/v2"
	"github.com/maypok86/otter/v2/stats"
)

func main() {
	counter := stats.NewCounter()
	c := otter.Must(&otter.Options[int, string]{
		MaximumSize:      2,
		ExpiryCalculator: otter.ExpiryWriting[int, string](time.Minute),
		StatsRecorder:    counter,
	})

	// Get with a loader is cache-aside in one call: on a miss otter calls the loader,
	// stores the value and returns it.
	loader := otter.LoaderFunc[int, string](func(ctx context.Context, id int) (string, error) {
		return loadUser(id), nil
	})
	ctx := context.Background()
	for _, id := range requests {
		before := loads
		v, err := c.Get(ctx, id, loader)
		if err != nil {
			panic(err)
		}
		if loads == before {
			fmt.Printf("user %d: hit  %s\n", id, v)
		} else {
			fmt.Printf("user %d: miss %s\n", id, v)
		}
	}
	c.CleanUp()
	s := counter.Snapshot()
	fmt.Printf("loads: %d, entries: %d, hits: %d, misses: %d, evictions: %d\n",
		loads, c.EstimatedSize(), s.Hits, s.Misses, s.Evictions)
}

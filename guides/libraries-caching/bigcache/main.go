// allegro/bigcache/v3: a sharded cache of []byte values, kept out of the garbage collector's way.
package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/allegro/bigcache/v3"
)

func main() {
	cfg := bigcache.DefaultConfig(10 * time.Minute) // entries live 10 minutes
	cfg.Shards = 16
	cfg.MaxEntriesInWindow = 1000
	cfg.HardMaxCacheSize = 1 // MB; 0 (the default) means no limit
	cfg.Verbose = false
	c, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	// Keys are strings and values are bytes: anything else is encoded by you.
	for _, id := range requests {
		key := strconv.Itoa(id)
		b, err := c.Get(key)
		if err == nil {
			fmt.Printf("user %d: hit  %s\n", id, b)
			continue
		}
		if !errors.Is(err, bigcache.ErrEntryNotFound) {
			panic(err)
		}
		v := loadUser(id)
		if err := c.Set(key, []byte(v)); err != nil {
			panic(err)
		}
		fmt.Printf("user %d: miss %s\n", id, v)
	}
	s := c.Stats()
	fmt.Printf("loads: %d, entries: %d, hits: %d, misses: %d, collisions: %d\n",
		loads, c.Len(), s.Hits, s.Misses, s.Collisions)
}

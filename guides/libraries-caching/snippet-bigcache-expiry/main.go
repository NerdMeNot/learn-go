// LifeWindow is when an entry may be removed, not when Get stops returning it.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/allegro/bigcache/v3"
)

func main() {
	cfg := bigcache.DefaultConfig(time.Second) // LifeWindow: 1s
	cfg.CleanWindow = 0                        // no background clean-up
	cfg.Shards = 16
	cfg.MaxEntriesInWindow = 100
	cfg.Verbose = false
	c, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	c.Set("user:1", []byte("user-1"))
	time.Sleep(2500 * time.Millisecond)

	v, err := c.Get("user:1")
	fmt.Printf("Get after 2.5s:         %q, err=%v\n", v, err)
	v, resp, err := c.GetWithInfo("user:1")
	fmt.Printf("GetWithInfo after 2.5s: %q, expired=%v, err=%v\n", v, resp.EntryStatus == bigcache.Expired, err)

	// DefaultConfig's CleanWindow is 1s: a goroutine removes expired entries every second.
	cfg.CleanWindow = time.Second
	d, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	defer d.Close()
	d.Set("user:1", []byte("user-1"))
	time.Sleep(2500 * time.Millisecond)
	v, err = d.Get("user:1")
	fmt.Printf("with CleanWindow 1s:    %q, err=%v\n", v, err)
}

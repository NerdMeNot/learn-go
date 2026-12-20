// How much memory an empty bigcache takes, with DefaultConfig and with a sized Config.
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/allegro/bigcache/v3"
)

func heapMiB() uint64 {
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return ms.HeapAlloc >> 20
}

func main() {
	fmt.Println("heap before:", heapMiB(), "MiB")

	c, err := bigcache.New(context.Background(), bigcache.DefaultConfig(10*time.Minute))
	if err != nil {
		panic(err)
	}
	fmt.Println("empty cache, DefaultConfig:", heapMiB(), "MiB")
	c.Close()
	c = nil
	fmt.Println("after Close:", heapMiB(), "MiB")

	cfg := bigcache.DefaultConfig(10 * time.Minute)
	cfg.Shards = 64
	cfg.MaxEntriesInWindow = 10_000 // entries expected within one LifeWindow
	cfg.MaxEntrySize = 256          // bytes, a guess at the typical entry
	sized, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		panic(err)
	}
	fmt.Println("empty cache, sized Config:", heapMiB(), "MiB")
	sized.Close()
}

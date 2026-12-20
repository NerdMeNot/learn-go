// The same Zipf workload through each cache, with room for 1,000 entries in each:
//
//	go run . hits      hit rate over 1,000,000 requests for 100,000 possible keys
//	go run . allocs    allocations, bytes and time per request, one goroutine
//	go run . parallel  time per request with every CPU making requests (b.RunParallel)
//
// A request is a Get, and a Set when the Get misses (cache-aside).
package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/allegro/bigcache/v3"
	"github.com/dgraph-io/ristretto/v2"
	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/maypok86/otter/v2"
)

const capacity = 1000

// value is what every cache stores: 1,000 bytes, so bigcache's limit in MB holds about
// as many entries as the others' limit in entries. The in-heap caches keep the slice
// header; bigcache copies the bytes in and out, as its API requires.
var value = make([]byte, 1000)

type cache interface {
	get(k uint64) bool
	set(k uint64)
	len() int
	close()
}

// mapCache is the map and mutex from std/main.go. With limit 0 it grows without end;
// with a limit it is the simplest bound to write by hand: empty the map when it is full.
type mapCache struct {
	mu    sync.Mutex
	m     map[uint64][]byte
	limit int
}

func (c *mapCache) get(k uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.m[k]
	return ok
}

func (c *mapCache) set(k uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.limit > 0 && len(c.m) >= c.limit {
		clear(c.m)
	}
	c.m[k] = value
}

func (c *mapCache) len() int { return len(c.m) }
func (c *mapCache) close()   {}

type lruCache struct{ c *lru.Cache[uint64, []byte] }

func (l lruCache) get(k uint64) bool { _, ok := l.c.Get(k); return ok }
func (l lruCache) set(k uint64)      { l.c.Add(k, value) }
func (l lruCache) len() int          { return l.c.Len() }
func (l lruCache) close()            {}

type ristrettoCache struct {
	c *ristretto.Cache[uint64, []byte]
}

func (r ristrettoCache) get(k uint64) bool { _, ok := r.c.Get(k); return ok }
func (r ristrettoCache) set(k uint64)      { r.c.Set(k, value, 1) }
func (r ristrettoCache) len() int {
	r.c.Wait()
	return int(r.c.Metrics.KeysAdded() - r.c.Metrics.KeysEvicted())
}
func (r ristrettoCache) close() { r.c.Close() }

type otterCache struct{ c *otter.Cache[uint64, []byte] }

func (o otterCache) get(k uint64) bool { _, ok := o.c.GetIfPresent(k); return ok }
func (o otterCache) set(k uint64)      { o.c.Set(k, value) }
func (o otterCache) len() int          { o.c.CleanUp(); return o.c.EstimatedSize() }
func (o otterCache) close()            {}

type bigCache struct{ c *bigcache.BigCache }

func (b bigCache) get(k uint64) bool {
	_, err := b.c.Get(strconv.FormatUint(k, 10))
	return err == nil
}
func (b bigCache) set(k uint64) { b.c.Set(strconv.FormatUint(k, 10), value) }
func (b bigCache) len() int     { return b.c.Len() }
func (b bigCache) close()       { b.c.Close() }

var caches = []struct {
	name string
	make func() cache
}{
	{"map, no limit", func() cache { return &mapCache{m: map[uint64][]byte{}} }},
	{"map, emptied when full", func() cache { return &mapCache{m: map[uint64][]byte{}, limit: capacity} }},
	{"golang-lru", func() cache {
		c, _ := lru.New[uint64, []byte](capacity)
		return lruCache{c}
	}},
	{"ristretto", func() cache {
		c, _ := ristretto.NewCache(&ristretto.Config[uint64, []byte]{
			NumCounters: 10 * capacity, MaxCost: capacity, BufferItems: 64,
			IgnoreInternalCost: true, Metrics: true,
		})
		return ristrettoCache{c}
	}},
	{"otter", func() cache {
		return otterCache{otter.Must(&otter.Options[uint64, []byte]{MaximumSize: capacity})}
	}},
	{"bigcache", func() cache {
		cfg := bigcache.DefaultConfig(time.Hour)
		cfg.Shards = 16
		cfg.MaxEntriesInWindow = capacity
		cfg.MaxEntrySize = 1100
		cfg.HardMaxCacheSize = 1 // MB
		cfg.Verbose = false
		c, _ := bigcache.New(context.Background(), cfg)
		return bigCache{c}
	}},
}

func main() {
	keys := zipfKeys(1_000_000, 100_000)
	switch os.Args[1] {
	case "hits":
		fmt.Printf("%-24s %9s %8s\n", "CACHE", "HIT RATE", "ENTRIES")
		for _, c := range caches {
			cc := c.make()
			hits := 0
			for _, k := range keys {
				if cc.get(k) {
					hits++
				} else {
					cc.set(k)
				}
			}
			fmt.Printf("%-24s %8.1f%% %8d\n", c.name, 100*float64(hits)/float64(len(keys)), cc.len())
			cc.close()
		}
	case "allocs":
		fmt.Printf("%-24s %10s %8s %8s\n", "CACHE", "ALLOCS/OP", "B/OP", "NS/OP")
		for _, c := range caches {
			r := testing.Benchmark(func(b *testing.B) {
				cc := c.make()
				defer cc.close()
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					k := keys[i%len(keys)]
					if !cc.get(k) {
						cc.set(k)
					}
				}
			})
			allocs := float64(r.MemAllocs) / float64(r.N)
			fmt.Printf("%-24s %10.2f %8d %8d\n", c.name, allocs, r.AllocedBytesPerOp(), r.NsPerOp())
		}
	case "parallel":
		fmt.Printf("%d CPUs\n%-24s %8s\n", runtime.GOMAXPROCS(0), "CACHE", "NS/OP")
		for _, c := range caches {
			r := testing.Benchmark(func(b *testing.B) {
				cc := c.make()
				defer cc.close()
				var next atomic.Int64
				b.ResetTimer()
				b.RunParallel(func(pb *testing.PB) {
					i := int(next.Add(100_000)) // each goroutine starts at a different place
					for pb.Next() {
						k := keys[i%len(keys)]
						if !cc.get(k) {
							cc.set(k)
						}
						i++
					}
				})
			})
			fmt.Printf("%-24s %8d\n", c.name, r.NsPerOp())
		}
	}
}

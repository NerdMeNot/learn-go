// Set maths on customer ids, then the same kind of set at a million ids: what it costs to hold.
package main

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"

	"github.com/RoaringBitmap/roaring/v2"
)

func main() {
	premium := roaring.BitmapOf(3, 5, 8, 13, 21, 34)
	emailed := roaring.BitmapOf(1, 2, 3, 5, 8, 100, 4_000_000_000)

	fmt.Println("premium        ", premium)
	fmt.Println("emailed        ", emailed)
	fmt.Println("both           ", roaring.And(premium, emailed))
	fmt.Println("premium, never emailed", roaring.AndNot(premium, emailed))
	fmt.Println("either         ", roaring.Or(premium, emailed).GetCardinality(), "customers")
	fmt.Println("is 8 premium?  ", premium.Contains(8))

	// Three sets of customer ids, each held as a roaring bitmap, a []uint32 and a map.
	everyone := make([]uint32, 0, 1_000_000)
	for id := uint32(0); id < 1_000_000; id++ {
		everyone = append(everyone, id)
	}
	everySeventh := make([]uint32, 0, 150_000)
	for id := uint32(0); id < 1_000_000; id += 7 {
		everySeventh = append(everySeventh, id)
	}
	r := rand.New(rand.NewPCG(1, 2))
	scattered := make([]uint32, 0, 1000)
	for len(scattered) < 1000 {
		scattered = append(scattered, r.Uint32())
	}

	fmt.Println()
	fmt.Printf("%-26s %10s %12s %12s %12s %12s  %s\n", "", "ids", "roaring", "unoptimized", "[]uint32", "map", "roaring holds them as")
	report("every id, 0 to 999,999", everyone)
	report("every 7th id", everySeventh)
	report("1,000 random ids", scattered)
}

func report(name string, ids []uint32) {
	rb := roaring.New()
	rb.AddMany(ids)
	before := rb.GetSizeInBytes()
	rb.RunOptimize()

	m := heapMiB(func() any {
		set := make(map[uint32]struct{})
		for _, id := range ids {
			set[id] = struct{}{}
		}
		return set
	})
	fmt.Printf("%-26s %10d %12s %12s %12s %12s  %s\n", name, rb.GetCardinality(),
		size(rb.GetSizeInBytes()), size(before), size(uint64(4*len(ids))), size(m), kinds(rb.Stats()))
}

// kinds says which of roaring's three container types hold the ids.
func kinds(st roaring.Statistics) string {
	var parts []string
	for _, k := range []struct {
		n    uint64
		name string
	}{{st.RunContainers, "run"}, {st.BitmapContainers, "bitmap"}, {st.ArrayContainers, "array"}} {
		if k.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", k.n, k.name))
		}
	}
	return strings.Join(parts, ", ")
}

// heapMiB returns how many bytes of heap the value that build returns is holding.
func heapMiB(build func() any) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	v := build()
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(v)
	return after.HeapAlloc - before.HeapAlloc
}

func size(n uint64) string {
	if n < 1<<10 {
		return fmt.Sprintf("%d bytes", n)
	}
	if n >= 1<<20 {
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
}

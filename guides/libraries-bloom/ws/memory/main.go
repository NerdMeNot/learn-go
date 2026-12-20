// What a million URLs cost in a map[string]struct{} and in a Bloom filter at a 1% false positive rate.
package main

import (
	"fmt"
	"runtime"

	"github.com/bits-and-blooms/bloom/v3"
)

func pageURL(i int) string {
	return fmt.Sprintf("https://example.com/page/%d", i)
}

func heap() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / 1e6
}

func main() {
	const n = 1_000_000

	before := heap()
	f := bloom.NewWithEstimates(n, 0.01)
	for i := 0; i < n; i++ {
		f.AddString(pageURL(i))
	}
	filterMB := heap() - before

	before = heap()
	set := make(map[string]struct{})
	for i := 0; i < n; i++ {
		set[pageURL(i)] = struct{}{}
	}
	mapMB := heap() - before

	fmt.Printf("Bloom filter, %d URLs: %5.1f MB\n", n, filterMB)
	fmt.Printf("map[string]struct{}:   %5.1f MB\n", mapMB)

	runtime.KeepAlive(f)
	runtime.KeepAlive(set)
}

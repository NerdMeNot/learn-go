package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

var cache [][]byte

func show(when string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	mb := func(n uint64) uint64 { return (n + 50<<20) / (100 << 20) * 100 }
	fmt.Printf("%-18s in use %3d MB,  empty but kept %3d MB\n",
		when, mb(m.HeapAlloc), mb(m.HeapIdle-m.HeapReleased))
}

func main() {
	for range 200_000 {
		b := make([]byte, 1024)
		for i := range b {
			b[i] = byte(i) // write to it, as real data would
		}
		cache = append(cache, b)
	}
	show("cache full")

	cache = nil
	runtime.GC()
	show("cache dropped")

	debug.FreeOSMemory()
	show("after handing back")
}

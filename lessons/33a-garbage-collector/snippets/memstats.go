package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

var cache [][]byte

// show prints the main MemStats fields, to the nearest 100 MB.
func show(when string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m) // stops the world briefly: fine now and then, not in a hot loop
	mb := func(n uint64) uint64 { return (n + 50<<20) / (100 << 20) * 100 }
	fmt.Printf("%-20s HeapAlloc %3d  HeapInuse %3d  HeapIdle %3d  HeapReleased %3d  Sys %3d\n",
		when, mb(m.HeapAlloc), mb(m.HeapInuse), mb(m.HeapIdle), mb(m.HeapReleased), mb(m.Sys))
}

func main() {
	fmt.Println("MB, to the nearest 100:")
	for range 200_000 {
		b := make([]byte, 1024)
		for i := range b {
			b[i] = byte(i) // touch every page, as real data would
		}
		cache = append(cache, b)
	}
	show("200 MB cached")
	cache = nil
	runtime.GC()
	show("after runtime.GC")
	debug.FreeOSMemory()
	show("after FreeOSMemory")
}

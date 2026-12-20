package main

import (
	"fmt"
	"runtime"
)

var parcels map[int]int // parcel number to weight

func inUseMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return (m.HeapAlloc + 5<<20) / (10 << 20) * 10 // to the nearest 10 MB
}

func main() {
	fmt.Println("MB in use, to the nearest 10:")
	parcels = map[int]int{}
	for i := range 1_000_000 {
		parcels[i] = i
	}
	fmt.Println("  a million parcels: ", inUseMB())
	for i := range 1_000_000 {
		delete(parcels, i)
	}
	fmt.Println("  all deleted, len", len(parcels), "", inUseMB())
	clear(parcels)
	fmt.Println("  after clear:       ", inUseMB())
	parcels = map[int]int{} // a new, empty map; the old one is garbage
	fmt.Println("  a new map:         ", inUseMB())
}

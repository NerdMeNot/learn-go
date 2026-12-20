package main

import (
	"fmt"
	"runtime"
	"slices"
)

var header []byte // all the program means to keep

// inUseMB collects the garbage and says how much memory is left.
func inUseMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

func main() {
	file := make([]byte, 100<<20) // a 100 MiB file, read whole
	header = file[:64]
	fmt.Println("sliced: 100 MB or more in use:", inUseMB() >= 100)

	header = slices.Clone(header) // our own copy of the 64 bytes
	fmt.Println("cloned: under 1 MB in use:    ", inUseMB() < 1)
}

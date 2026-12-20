package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

// rssMB is the process's resident memory, as the kernel (and your container
// dashboard) sees it.
func rssMB() int {
	b, _ := os.ReadFile("/proc/self/statm")
	pages, _ := strconv.Atoi(strings.Fields(string(b))[1])
	return pages * os.Getpagesize() >> 20
}

func size(mb int) string {
	if mb < 50 {
		return "under 50 MB"
	}
	return "150 MB or more"
}

var cache [][]byte

func main() {
	for range 200_000 { // a 200 MB spike: a big batch, a report, a burst of requests
		b := make([]byte, 1024)
		for i := range b {
			b[i] = byte(i)
		}
		cache = append(cache, b)
	}
	cache = nil          // drop it all
	debug.FreeOSMemory() // collect it, and give the free pages back to the OS now

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("live heap after the spike:", size(int(m.HeapAlloc>>20)))
	fmt.Println("resident memory (RSS):    ", size(rssMB()))
}

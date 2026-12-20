package main

import (
	"fmt"
	"runtime"
)

var sink []byte

func main() {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	// Allocate 1,000 buffers of 1 MiB and drop each one at once: about 1 GiB of
	// garbage, and no free anywhere.
	for range 1000 {
		buf := make([]byte, 1<<20)
		buf[0] = 1
		sink = buf
	}

	runtime.ReadMemStats(&after)
	fmt.Println("allocated over 1000 MiB in total:", after.TotalAlloc-before.TotalAlloc > 1000<<20)
	fmt.Println("the collector ran:", after.NumGC > before.NumGC)
	fmt.Println("live heap now under 16 MiB:", after.HeapAlloc < 16<<20)
	fmt.Println("the last buffer is still here:", len(sink) == 1<<20)
}

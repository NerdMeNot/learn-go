package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func main() {
	keep := make([]byte, 20<<20) // 20 MB that we hold on to

	var m runtime.MemStats
	for _, percent := range []int{50, 100, 400} {
		debug.SetGCPercent(percent) // the same setting as GOGC
		runtime.GC()
		runtime.ReadMemStats(&m)
		goal := (m.NextGC + 5<<20) / (10 << 20) * 10 // to the nearest 10 MB
		fmt.Printf("GOGC=%-3d  next collection when the heap is about %d MB\n", percent, goal)
	}
	runtime.KeepAlive(keep)
}

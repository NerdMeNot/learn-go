package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(1) // one P, so the pool's per-P caches give the same answer every run
	made := 0
	pool := sync.Pool{New: func() any { made++; return new([4096]byte) }}

	for gcs := range 3 {
		pool.Put(new([4096]byte)) // a buffer waiting in the pool
		for range gcs {
			runtime.GC()
		}
		before := made
		pool.Get()
		fmt.Printf("after %d GCs: Get had to call New %d time(s)\n", gcs, made-before)
		runtime.GC() // start the next round with an empty pool
		runtime.GC()
	}
}

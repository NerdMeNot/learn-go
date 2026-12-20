// Two of xsync's queues: how big is a bounded one, and what does an unbounded one do with no reader?
package main

import (
	"fmt"
	"runtime"

	"github.com/puzpuzpuz/xsync/v4"
)

func heapMB() uint64 {
	runtime.GC()
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return s.HeapAlloc >> 20
}

func main() {
	bounded := xsync.NewMPMCQueue[int](1000)
	held := 0
	for bounded.TryEnqueue(held) {
		held++
	}
	fmt.Println("asked for room for 1000, it took", held)
	first, _ := bounded.TryDequeue()
	fmt.Println("first out:", first)

	const items = 5_000_000
	unbounded := xsync.NewUMPSCQueue[int]()
	before := heapMB()
	for i := range items {
		unbounded.Enqueue(i)
	}
	fmt.Printf("\nenqueued %d items with nobody reading, and nothing blocked\n", items)
	fmt.Printf("heap before: %d MB, after: %d MB\n", before, heapMB())

	last := 0
	for range items {
		last = unbounded.Dequeue()
	}
	fmt.Println("read them all back, last one:", last)
}

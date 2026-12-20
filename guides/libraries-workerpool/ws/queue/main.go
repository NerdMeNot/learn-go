// The queue has no limit: one worker, stuck, and a million tasks submitted behind it.
package main

import (
	"fmt"
	"runtime"
	"time"

	"github.com/gammazero/workerpool"
)

func heapMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc / 1024 / 1024
}

func main() {
	pool := workerpool.New(1)
	stuck := make(chan struct{})
	pool.Do(func() { <-stuck }) // the only worker is busy, and stays busy

	before := heapMB()
	start := time.Now()
	for i := range 1_000_000 {
		pool.Do(func() { _ = i })
	}
	fmt.Println("a million calls to Do took", time.Since(start).Round(time.Millisecond))

	time.Sleep(100 * time.Millisecond)
	fmt.Println("waiting in the queue:", pool.WaitingQueueSize())
	fmt.Println("heap grew by about", heapMB()-before, "MB")

	close(stuck)
	pool.StopWait()
	fmt.Println("after StopWait, waiting:", pool.WaitingQueueSize())
}

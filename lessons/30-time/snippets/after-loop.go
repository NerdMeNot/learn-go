package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	events := make(chan int, 1)
	for i := 0; i < 500_000; i++ {
		events <- i
		select {
		case <-events:
		case <-time.After(time.Hour): // a new one-hour timer on every pass
		}
	}
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("over 50 MB still in use:", m.HeapAlloc > 50<<20)
}

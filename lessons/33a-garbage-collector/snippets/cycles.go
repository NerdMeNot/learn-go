package main

import (
	"fmt"
	"runtime"
)

var sink []byte

func main() {
	for range 1_000_000 {
		sink = make([]byte, 1024) // 1 KB, dropped on the next time round
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("asked for over 900 MB in total:", m.TotalAlloc > 900<<20)
	fmt.Println("heap holds under 100 MB now:   ", m.HeapAlloc < 100<<20)
	fmt.Println("the collector has run:         ", m.NumGC > 0)
}

package main

import (
	"fmt"
	"runtime"
)

func main() {
	data := make([]byte, 100<<20) // 100 MiB
	header := data[:64:64]        // length 64 and capacity 64: append can't write into data
	data = nil

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("header:", len(header), "bytes, first", header[0], " live heap still 100 MB or more:", m.HeapAlloc>>20 >= 100)

	more := header[:65] // past the capacity
	fmt.Println(len(more))
}

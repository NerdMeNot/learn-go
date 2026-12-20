package main

import (
	"fmt"
	"runtime"
)

func liveMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

func main() {
	data := make([]byte, 100<<20) // 100 MiB, still in scope until main returns
	data[0] = 1
	fmt.Println("in use, live heap 100 MB or more:", liveMB() >= 100, data[0])
	fmt.Println("never used again, live heap under 1 MB:", liveMB() < 1)
}

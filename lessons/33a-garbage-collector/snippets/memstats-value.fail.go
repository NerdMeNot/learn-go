package main

import (
	"fmt"
	"runtime"
)

func main() {
	var m runtime.MemStats
	runtime.ReadMemStats(m)
	fmt.Println("heap:", m.HeapAlloc)
}

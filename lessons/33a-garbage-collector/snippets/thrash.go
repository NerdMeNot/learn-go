package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

var live [][]byte
var sink []byte

// cycles counts collections while the program makes 1 GB of garbage.
func cycles() uint32 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	start := m.NumGC
	for range 1 << 20 {
		sink = make([]byte, 1024)
	}
	runtime.ReadMemStats(&m)
	return m.NumGC - start
}

func main() {
	for range 100_000 {
		live = append(live, make([]byte, 1024)) // 100 MB the program really needs
	}
	normal := cycles()

	debug.SetMemoryLimit(50 << 20) // a limit set too low: below the live heap
	tight := cycles()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("more than twice the cycles with the limit:", tight > 2*normal)
	fmt.Println("heap still above the 50 MB limit:", m.HeapAlloc > 50<<20)
	fmt.Println("the program finished: true")
}

package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
)

var live [][]byte // 20 MB the program keeps
var sink []byte   // garbage: each new slice replaces the last

func read(name string) float64 {
	s := []metrics.Sample{{Name: name}}
	metrics.Read(s)
	return float64(s[0].Value.Uint64())
}

// cycles counts the collections while the program allocates 400 MB of garbage.
func cycles() uint32 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	before := m.NumGC
	for range 400_000 {
		sink = make([]byte, 1024)
	}
	runtime.ReadMemStats(&m)
	return m.NumGC - before
}

func main() {
	for range 20_000 {
		live = append(live, make([]byte, 1024))
	}
	fmt.Println("live heap: about 20 MB; generations: none")
	n := map[int]uint32{}
	for _, gogc := range []int{50, 100, 400} {
		debug.SetGCPercent(gogc) // what GOGC=50 and so on set at start-up
		runtime.GC()
		goal := read("/gc/heap/goal:bytes") / read("/gc/heap/live:bytes")
		fmt.Printf("GOGC=%d: heap goal = %.1f x the live heap\n", gogc, goal)
		n[gogc] = cycles()
	}
	fmt.Println("more cycles at GOGC=50 than at 100:", n[50] > n[100])
	fmt.Println("fewer cycles at GOGC=400 than at 100:", n[400] < n[100])
}

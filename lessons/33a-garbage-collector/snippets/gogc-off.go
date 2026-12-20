package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

var sink []byte

// churn makes 200 MB of garbage and reports the cycles and the largest heap seen.
func churn() (cycles uint32, peakMB uint64) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	start := m.NumGC
	for i := range 200_000 {
		sink = make([]byte, 1024)
		if i%10_000 == 0 {
			runtime.ReadMemStats(&m)
			peakMB = max(peakMB, m.HeapAlloc>>20)
		}
	}
	runtime.ReadMemStats(&m)
	return m.NumGC - start, peakMB
}

func main() {
	debug.SetGCPercent(-1) // GOGC=off
	cycles, peak := churn()
	fmt.Println("GOGC=off:            cycles:", cycles, " heap reached 150 MB:", peak >= 150)

	debug.SetMemoryLimit(64 << 20) // GOMEMLIMIT=64MiB, GOGC still off
	runtime.GC()
	cycles, peak = churn()
	fmt.Println("GOGC=off, 64 MiB limit: cycles > 0:", cycles > 0, " heap stayed under 64 MB:", peak < 64)
}

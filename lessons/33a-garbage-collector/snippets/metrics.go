package main

import (
	"fmt"
	"runtime/metrics"
)

var sink []byte

func main() {
	samples := []metrics.Sample{
		{Name: "/gc/gogc:percent"},
		{Name: "/gc/gomemlimit:bytes"},
		{Name: "/gc/heap/allocs:objects"},
		{Name: "/gc/heap/goal:bytes"},
		{Name: "/sched/gomaxprocs:threads"},
	}
	metrics.Read(samples)
	before := samples[2].Value.Uint64()

	for range 1000 {
		sink = make([]byte, 1024) // 1000 heap allocations
	}

	metrics.Read(samples)
	fmt.Println("GOGC:", samples[0].Value.Uint64())
	fmt.Println("memory limit:", samples[1].Value.Uint64())
	fmt.Println("allocations counted:", samples[2].Value.Uint64()-before)
	fmt.Println("heap goal, MB:", samples[3].Value.Uint64()>>20)
	fmt.Println("GOMAXPROCS:", samples[4].Value.Uint64())
}

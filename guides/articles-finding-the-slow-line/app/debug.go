package shop

import (
	"encoding/json"
	"net/http"
	"runtime"
	"runtime/metrics"
	"syscall"
)

// RuntimeStats is what /debug/runtime returns: counters from runtime/metrics,
// which only go up, so a client can subtract two readings.
type RuntimeStats struct {
	GCCycles     uint64  `json:"gc_cycles"`
	AllocBytes   uint64  `json:"alloc_bytes"`
	AllocObjects uint64  `json:"alloc_objects"`
	GCCPU        float64 `json:"gc_cpu_seconds"`
	TotalCPU     float64 `json:"total_cpu_seconds"`
	IdleCPU      float64 `json:"idle_cpu_seconds"`
	MaxRSS       int64   `json:"max_rss_bytes"`
}

var names = []string{
	"/gc/cycles/total:gc-cycles",
	"/gc/heap/allocs:bytes",
	"/gc/heap/allocs:objects",
	"/cpu/classes/gc/total:cpu-seconds",
	"/cpu/classes/total:cpu-seconds",
	"/cpu/classes/idle:cpu-seconds",
}

func runtimeStats(w http.ResponseWriter, r *http.Request) {
	samples := make([]metrics.Sample, len(names))
	for i, n := range names {
		samples[i].Name = n
	}
	metrics.Read(samples)
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	maxRSS := ru.Maxrss * 1024 // Linux reports kilobytes
	if runtime.GOOS == "darwin" {
		maxRSS = ru.Maxrss // macOS reports bytes
	}
	json.NewEncoder(w).Encode(RuntimeStats{
		GCCycles:     samples[0].Value.Uint64(),
		AllocBytes:   samples[1].Value.Uint64(),
		AllocObjects: samples[2].Value.Uint64(),
		GCCPU:        samples[3].Value.Float64(),
		TotalCPU:     samples[4].Value.Float64(),
		IdleCPU:      samples[5].Value.Float64(),
		MaxRSS:       maxRSS,
	})
}

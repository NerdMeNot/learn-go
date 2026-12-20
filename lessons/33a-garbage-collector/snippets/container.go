package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

// cgroup reads one of this container's limits (cgroup v2), or says it can't.
func cgroup(file string) string {
	b, err := os.ReadFile("/sys/fs/cgroup/" + file)
	if err != nil {
		return "not readable: " + err.Error()
	}
	return strings.TrimSpace(string(b))
}

func main() {
	fmt.Println("cpu.max:   ", cgroup("cpu.max"), "(quota and period; max means no limit)")
	fmt.Println("CPUs:      ", runtime.NumCPU(), " GOMAXPROCS:", runtime.GOMAXPROCS(0))
	fmt.Println("memory.max:", cgroup("memory.max"))
	limit := debug.SetMemoryLimit(-1) // a negative value only reads it
	fmt.Println("Go's memory limit is unset (math.MaxInt64):", limit == math.MaxInt64)
}

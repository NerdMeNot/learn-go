package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"strings"
)

var cache = map[int]string{}

// remember keeps 1 KiB per call, for good.
func remember(id int) { cache[id] = strings.Repeat("r", 1024) }

// render builds 64 KiB per call and keeps none of it.
func render(id int) int { return len(strings.Repeat("x", 64*1024)) + id }

func writeHeap(name string) {
	runtime.GC() // a heap profile shows the heap as of the last finished GC
	f, _ := os.Create(name)
	pprof.WriteHeapProfile(f)
	f.Close()
}

// pprofTop shows only samples with remember or render on the stack, with percentages
// of those: the profile also holds the allocations of writing the profile itself.
func pprofTop(args ...string) {
	args = append([]string{"-top", "-nodecount=5", "-focus=main.(remember|render)", "-relative_percentages"}, args...)
	fmt.Println("$ go tool pprof", strings.Join(args, " "))
	out, err := exec.Command("go", append([]string{"tool", "pprof"}, args...)...).CombinedOutput()
	if err != nil {
		panic(err)
	}
	fmt.Print(string(out))
}

func main() {
	runtime.MemProfileRate = 1 // record every allocation, not one per 512 KiB
	for i := range 100 {
		remember(i)
		render(i)
	}
	writeHeap("before.pprof")
	for i := 100; i < 300; i++ {
		remember(i)
		render(i)
	}
	writeHeap("after.pprof")

	pprofTop("-sample_index=alloc_space", "after.pprof")
	pprofTop("-sample_index=inuse_space", "after.pprof")
	pprofTop("-sample_index=inuse_space", "-base=before.pprof", "after.pprof")
}

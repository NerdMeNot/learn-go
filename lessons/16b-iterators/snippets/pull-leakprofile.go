package main

import (
	"bytes"
	"fmt"
	"iter"
	"maps"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
)

// Both functions read one value and walk away. Both leave a goroutine behind.
func pullOne() {
	next, _ := iter.Pull(slices.Values([]int{1, 2, 3}))
	next()
}

func chanOne() {
	ch := make(chan int)
	go func() {
		for _, v := range []int{1, 2, 3} {
			ch <- v
		}
	}()
	<-ch
}

func main() {
	for range 3 {
		pullOne()
		chanOne()
	}
	fmt.Println("goroutines besides main:", runtime.NumGoroutine()-1)

	// What each one is waiting on, from the goroutine profile: "goroutine 7 [chan send]:".
	var all bytes.Buffer
	pprof.Lookup("goroutine").WriteTo(&all, 2)
	states := map[string]int{}
	for line := range strings.Lines(all.String()) {
		if strings.HasPrefix(line, "goroutine ") {
			_, state, _ := strings.Cut(line, "[")
			state, _, _ = strings.Cut(state, "]")
			states[state]++
		}
	}
	for _, state := range slices.Sorted(maps.Keys(states)) {
		fmt.Printf("  %d in [%s]\n", states[state], state)
	}

	var buf bytes.Buffer
	pprof.Lookup("goroutineleak").WriteTo(&buf, 1)
	for line := range strings.Lines(buf.String()) {
		f := strings.Fields(line)
		switch {
		case strings.HasPrefix(line, "goroutineleak"):
			fmt.Print(line) // "goroutineleak profile: total N"
		case len(f) == 4 && strings.HasPrefix(f[2], "main."):
			fn, _, _ := strings.Cut(f[2], "+") // drop the addresses and offsets
			fmt.Println("  leaked in", fn, "at", f[3])
		}
	}
}

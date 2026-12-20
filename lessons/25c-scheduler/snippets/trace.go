package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"runtime/trace"
	"slices"
	"strings"
	"sync"
	"time"
)

func main() {
	f, err := os.Create("trace.out")
	if err != nil {
		panic(err)
	}
	if err := trace.Start(f); err != nil { // record everything from here...
		panic(err)
	}
	ctx, task := trace.NewTask(context.Background(), "squares") // a named unit of work
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			trace.WithRegion(ctx, "square", func() { // a named stretch of one goroutine's time
				time.Sleep(time.Duration(i) * time.Millisecond)
			})
		})
	}
	wg.Wait()
	task.End()
	trace.Stop() // ...to here
	f.Close()

	// `go tool trace trace.out` opens the trace in a browser. Its -d=parsed mode prints the
	// events as text instead; count them by kind.
	out, err := exec.Command("go", "tool", "trace", "-d=parsed", "trace.out").Output()
	if err != nil {
		panic(err)
	}
	counts := map[string]int{}
	for line := range strings.Lines(string(out)) {
		if fields := strings.Fields(line); len(fields) > 3 && strings.HasPrefix(line, "M=") {
			counts[fields[3]]++
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(counts)) {
		fmt.Printf("%-16s %d\n", kind, counts[kind])
	}
}

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime/trace"
	"sync"
	"time"
)

var mu sync.Mutex

func holdLock(d time.Duration) {
	mu.Lock()
	time.Sleep(d)
	mu.Unlock()
}

func main() {
	// No SetBlockProfileRate, no SetMutexProfileFraction: the trace records every wait anyway.
	f, _ := os.Create("trace.out")
	trace.Start(f)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { holdLock(20 * time.Millisecond) })
	}
	wg.Wait()
	trace.Stop()
	f.Close()

	// The same as, in a terminal:
	//   go tool trace -pprof=sync trace.out > sync.pprof
	//   go tool pprof -top sync.pprof
	profile, err := exec.Command("go", "tool", "trace", "-pprof=sync", "trace.out").Output()
	if err != nil {
		panic(err)
	}
	os.WriteFile("sync.pprof", profile, 0o644)
	out, err := exec.Command("go", "tool", "pprof", "-top", "sync.pprof").CombinedOutput()
	if err != nil {
		panic(err)
	}
	fmt.Print(string(out))
}

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"
)

var mu sync.Mutex

// holdLock keeps the lock for d: everyone else waits.
func holdLock(d time.Duration) {
	mu.Lock()
	time.Sleep(d)
	mu.Unlock()
}

func waitForResult(results chan int) int { return <-results }

func main() {
	runtime.SetBlockProfileRate(1)     // record every blocking event
	runtime.SetMutexProfileFraction(1) // record every contended unlock

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { holdLock(20 * time.Millisecond) })
	}
	results := make(chan int)
	go func() { time.Sleep(50 * time.Millisecond); results <- 1 }()
	waitForResult(results)
	wg.Wait()

	for _, name := range []string{"block", "mutex"} {
		f, _ := os.Create(name + ".pprof")
		pprof.Lookup(name).WriteTo(f, 0)
		f.Close()
		fmt.Printf("$ go tool pprof -top %s.pprof\n", name)
		out, err := exec.Command("go", "tool", "pprof", "-top", name+".pprof").CombinedOutput()
		if err != nil {
			panic(err)
		}
		fmt.Print(string(out))
	}
}

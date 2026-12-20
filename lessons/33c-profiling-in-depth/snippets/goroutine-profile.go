package main

import (
	"fmt"
	"os"
	"runtime/pprof"
	"sync"
	"time"
)

func waitForJob(jobs chan int) { <-jobs }

func waitForLock(mu *sync.Mutex) {
	mu.Lock()
	mu.Unlock()
}

func main() {
	jobs := make(chan int)
	var mu sync.Mutex
	mu.Lock()
	for range 3 {
		go waitForJob(jobs)
	}
	for range 2 {
		go waitForLock(&mu)
	}
	time.Sleep(50 * time.Millisecond) // let all five reach their wait

	p := pprof.Lookup("goroutine")
	fmt.Println("goroutines:", p.Count())
	p.WriteTo(os.Stdout, 1) // debug=1: one entry per distinct stack, with a count
}

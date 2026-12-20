package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"syscall"
	"time"
)

func main() {
	runtime.GOMAXPROCS(2) // two Ps: at most two goroutines run Go code at once

	for range 4 { // 4 goroutines that always want a CPU
		go func() {
			for {
			}
		}()
	}
	block := make(chan struct{})
	for range 10 { // 10 goroutines waiting on a channel
		go func() { <-block }()
	}
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		panic(err)
	}
	for range 3 { // 3 goroutines inside a read(2) system call that never returns
		go func() { syscall.Read(fds[0], make([]byte, 1)) }()
	}
	time.Sleep(100 * time.Millisecond) // let them all get where they are going

	names := []string{
		"/sched/gomaxprocs:threads",
		"/sched/threads/total:threads",
		"/sched/goroutines:goroutines",
		"/sched/goroutines/running:goroutines",
		"/sched/goroutines/runnable:goroutines",
		"/sched/goroutines/waiting:goroutines",
		"/sched/goroutines/not-in-go:goroutines",
	}
	samples := make([]metrics.Sample, len(names))
	for i, name := range names {
		samples[i].Name = name
	}
	metrics.Read(samples)
	for _, s := range samples {
		fmt.Printf("%-40s %d\n", s.Name, s.Value.Uint64())
	}
	fmt.Printf("%-40s %d\n", "runtime.NumGoroutine()", runtime.NumGoroutine())
}

package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"time"
)

func main() {
	for range 1000 {
		go func() { time.Sleep(time.Minute) }()
	}
	time.Sleep(100 * time.Millisecond) // let them all fall asleep

	// Ask the runtime how many OS threads it has.
	threads := []metrics.Sample{{Name: "/sched/threads/total:threads"}}
	metrics.Read(threads)
	fmt.Println("goroutines:", runtime.NumGoroutine())
	fmt.Println("OS threads:", threads[0].Value.Uint64())
}

package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// osThreads reads the process's thread count from Linux's /proc.
func osThreads() string {
	status, _ := os.ReadFile("/proc/self/status")
	for line := range strings.Lines(string(status)) {
		if v, ok := strings.CutPrefix(line, "Threads:"); ok {
			return strings.TrimSpace(v)
		}
	}
	return "?"
}

func main() {
	const tasks = 1000
	start := time.Now()
	var asleep, wg sync.WaitGroup
	asleep.Add(tasks)
	for range tasks {
		wg.Go(func() {
			asleep.Done()
			time.Sleep(time.Second) // waiting, not computing
		})
	}
	asleep.Wait()
	fmt.Println("goroutines asleep:", tasks)
	fmt.Println("OS threads:", osThreads())
	wg.Wait()
	fmt.Println("all done in under 2s:", time.Since(start) < 2*time.Second)
}

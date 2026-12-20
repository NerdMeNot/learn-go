package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	arrived := sync.NewCond(&mu) // tied to the lock that guards jobs
	var jobs []string
	done := make(chan bool)

	go func() { // the printer
		mu.Lock()
		defer mu.Unlock()
		for len(jobs) == 0 {
			arrived.Wait() // hand back the lock and sleep
		}
		fmt.Println("printing", jobs[0])
		done <- true
	}()

	mu.Lock()
	jobs = append(jobs, "report.pdf")
	arrived.Signal() // wake the sleeper
	mu.Unlock()
	<-done
}

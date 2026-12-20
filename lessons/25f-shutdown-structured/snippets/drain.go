package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// run gives 2 workers a queue of 10 jobs and sends the stop signal while each
// worker is in the middle of its first job.
func run(policy string) {
	ctx, cancel := context.WithCancel(context.Background()) // cancelled by "SIGTERM"
	queue := make(chan int, 10)
	for n := 1; n <= 10; n++ {
		queue <- n
	}
	close(queue) // intake has stopped: nothing new will be queued

	inHand := make(chan struct{}, 2)
	var done atomic.Int32
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			first := true
			for range queue {
				if first { // the job in hand when the signal arrives
					first = false
					inHand <- struct{}{}
					<-ctx.Done()
				}
				done.Add(1) // the job is finished, never cut in half
				if policy == "abandon" && ctx.Err() != nil {
					return // stop between jobs; the rest stay queued
				}
			}
		})
	}
	<-inHand
	<-inHand
	cancel() // the signal
	wg.Wait()
	fmt.Printf("%-8s jobs done: %2d, left in the queue: %d\n", policy+":", done.Load(), len(queue))
}

func main() {
	run("drain")   // finish everything queued
	run("abandon") // finish the job in hand only
}

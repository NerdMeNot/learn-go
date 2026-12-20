// Stop against StopWait: what happens to the tasks that are still waiting in the queue?
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gammazero/workerpool"
)

func run(title string, stop func(*workerpool.WorkerPool)) {
	pool := workerpool.New(2)

	var finished atomic.Int32
	for range 6 {
		err := pool.Do(func() {
			time.Sleep(50 * time.Millisecond)
			finished.Add(1)
		})
		if err != nil {
			fmt.Println("do:", err)
		}
	}

	stop(pool)
	fmt.Printf("%s: %d of 6 finished\n", title, finished.Load())
	fmt.Println("Do afterwards returns:", pool.Do(func() {}))
}

func main() {
	run("Stop", (*workerpool.WorkerPool).Stop)
	run("StopWait", (*workerpool.WorkerPool).StopWait)
}

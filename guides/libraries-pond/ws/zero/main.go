// NewPool(0) is a pool with no limit: ten tasks, one pool of three and one of "zero".
package main

import (
	"fmt"
	"time"

	"github.com/alitto/pond/v2"
)

func run(size int) {
	pool := pond.NewPool(size)
	gate := make(chan struct{})

	for range 10 {
		pool.Go(func() {
			<-gate
		})
	}
	time.Sleep(50 * time.Millisecond)

	fmt.Printf("NewPool(%d): running %d, waiting %d, limit %d\n",
		size, pool.RunningWorkers(), pool.WaitingTasks(), pool.MaxConcurrency())

	close(gate)
	pool.StopAndWait()
}

func main() {
	run(3)
	run(0)
}

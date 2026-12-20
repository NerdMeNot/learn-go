// A task that gives more work to its own pool, with Do and then with DoWait.
package main

import (
	"fmt"
	"time"

	"github.com/gammazero/workerpool"
)

func try(title string, submit func(pool *workerpool.WorkerPool, inner func())) {
	fmt.Println(title)
	pool := workerpool.New(1)

	done := make(chan string, 1)
	pool.Do(func() {
		submit(pool, func() {})
		done <- "outer task finished"
	})

	select {
	case msg := <-done:
		fmt.Println(msg)
		pool.StopWait()
	case <-time.After(time.Second):
		fmt.Println("nothing after 1s; waiting in the queue =", pool.WaitingQueueSize())
	}
}

func main() {
	try("a pool of one, inner task with Do:", func(pool *workerpool.WorkerPool, inner func()) {
		pool.Do(inner)
	})
	fmt.Println()
	try("a pool of one, inner task with DoWait:", func(pool *workerpool.WorkerPool, inner func()) {
		pool.DoWait(inner)
	})
}

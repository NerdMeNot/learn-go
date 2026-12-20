package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// ctx is cancelled when SIGINT (Ctrl-C) or SIGTERM arrives.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Go(func() { // the worker: finishes the job in hand, then stops
		for {
			select {
			case n := <-jobs:
				time.Sleep(50 * time.Millisecond) // the job
				fmt.Println("worker: finished job", n)
			case <-ctx.Done():
				fmt.Println("worker: stopping")
				return
			}
		}
	})

	for n := 1; n <= 3; n++ {
		jobs <- n
	}
	// What Kubernetes or Ctrl-C would do: send this process a SIGTERM.
	syscall.Kill(os.Getpid(), syscall.SIGTERM)

	wg.Wait() // main owns the worker: it waits for it before returning
	fmt.Println("main: cause:", context.Cause(ctx))
	fmt.Println("main: clean exit")
}

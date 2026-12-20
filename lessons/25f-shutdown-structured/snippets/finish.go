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
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	orders := make(chan int)
	var wg sync.WaitGroup
	wg.Go(func() { // the worker
		for {
			select {
			case n := <-orders:
				time.Sleep(50 * time.Millisecond) // saving it
				fmt.Println("saved order", n)
			case <-ctx.Done():
				fmt.Println("worker: stopping")
				return
			}
		}
	})

	for n := 1; n <= 3; n++ {
		orders <- n
	}
	syscall.Kill(os.Getpid(), syscall.SIGTERM) // told to stop, mid-order

	wg.Wait() // don't leave until the worker has
	fmt.Println("main: done")
}

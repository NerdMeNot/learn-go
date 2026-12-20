package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	// Run this, in its own goroutine, once ctx is done.
	stop := context.AfterFunc(ctx, func() {
		fmt.Println("cleanup ran:", ctx.Err())
		close(done)
	})

	cancel()
	<-done
	fmt.Println("stop() after it ran:", stop()) // false: too late to stop it

	// Registered, then stopped before the context ends: it never runs.
	ctx2, cancel2 := context.WithCancel(context.Background())
	stop2 := context.AfterFunc(ctx2, func() { fmt.Println("never printed") })
	fmt.Println("stop() before cancel:", stop2()) // true: it will not run
	cancel2()
}

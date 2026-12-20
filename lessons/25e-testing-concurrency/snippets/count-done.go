package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done) // "I've finished"
		<-ctx.Done()
	}()
	cancel()

	<-done // wait to hear it
	fmt.Println("the goroutine has finished")
}

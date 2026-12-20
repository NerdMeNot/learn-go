package main

import (
	"context"
	"fmt"
	"runtime"
)

func main() {
	before := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-ctx.Done() // waits to be told to stop
	}()
	cancel() // told

	fmt.Println("left behind:", runtime.NumGoroutine()-before)
}

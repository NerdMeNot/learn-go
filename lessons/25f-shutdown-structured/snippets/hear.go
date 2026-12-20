package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	defer fmt.Println("tidying up")

	fmt.Println("working until told to stop")
	syscall.Kill(os.Getpid(), syscall.SIGTERM) // pretend someone asked

	<-ctx.Done()
	fmt.Println("told to stop:", context.Cause(ctx))
}

package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var errShutdown = errors.New("server shutting down")

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errShutdown)

	fmt.Println("Err():  ", ctx.Err())          // still the generic error
	fmt.Println("Cause():", context.Cause(ctx)) // the reason given to cancel
	fmt.Println("is errShutdown:", errors.Is(context.Cause(ctx), errShutdown))

	// The same for a timeout: say why the deadline was set.
	tctx, tcancel := context.WithTimeoutCause(context.Background(), 10*time.Millisecond,
		errors.New("lookup took longer than 10ms"))
	defer tcancel()
	<-tctx.Done()
	fmt.Println("Err():  ", tctx.Err())
	fmt.Println("Cause():", context.Cause(tctx))
}

// Run a job every 200ms until told to stop, and cancel a job set for later.
package main

import (
	"context"
	"fmt"
	"time"
)

// every runs job once per tick until ctx is done.
func every(ctx context.Context, d time.Duration, job func()) {
	ticker := time.NewTicker(d)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			job()
		}
	}
}

func main() {
	// ctx is "done" after 700ms. In a server it would be done at shutdown.
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()

	start := time.Now()
	runs := 0
	every(ctx, 200*time.Millisecond, func() {
		runs++
		since := time.Since(start).Round(100 * time.Millisecond)
		fmt.Println("run", runs, "after about", since)
	})
	fmt.Println("stopped:", ctx.Err())

	// One job, once, in an hour. Stop cancels it if it hasn't started.
	reminder := time.AfterFunc(time.Hour, func() { fmt.Println("never printed") })
	fmt.Println("reminder cancelled:", reminder.Stop())
}

// A token bucket: 10 events a second (one token every 100ms), burst 3.
// Wait blocks until a token is free; the times show the rate.
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 3)
	ctx := context.Background()

	start := time.Now()
	var third time.Duration
	for i := 1; i <= 8; i++ {
		if err := lim.Wait(ctx); err != nil {
			fmt.Println("wait:", err)
			return
		}
		at := time.Since(start)
		if i == 3 {
			third = at
		}
		fmt.Printf("request %d at %4dms\n", i, at.Milliseconds())
	}
	// After the burst of 3, the rate shows: 5 more requests, one per token.
	after := time.Since(start) - third
	fmt.Printf("requests 4-8 took %v: %.1f per second\n",
		after.Round(10*time.Millisecond), 5/after.Seconds())
}

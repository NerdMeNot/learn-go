// Reserve books a future token and says how long to wait for it; Wait
// refuses up front when a deadline or the burst makes it impossible.
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 3)
	lim.AllowN(time.Now(), 3) // empty the bucket

	r := lim.Reserve()
	fmt.Println("reserved; ok:", r.OK(), "delay about", r.Delay().Round(10*time.Millisecond))
	r.Cancel() // not going to use it: the token goes back

	// More than the burst can never be granted.
	fmt.Println("ReserveN(5) with burst 3, ok:", lim.ReserveN(time.Now(), 5).OK())

	ctx := context.Background()
	fmt.Println("WaitN(5):", lim.WaitN(ctx, 5))

	// A deadline shorter than the wait: Wait returns at once instead of sleeping.
	tctx, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := lim.Wait(tctx)
	fmt.Println("Wait with 20ms left:", err)
	fmt.Println("returned without waiting:", time.Since(start) < 10*time.Millisecond)
}

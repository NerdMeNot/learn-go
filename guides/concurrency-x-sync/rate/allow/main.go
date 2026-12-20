// Allow never waits: it says yes while there are tokens and no after that,
// for a caller that drops or rejects the extra events.
package main

import (
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 3)

	allowed, dropped := 0, 0
	for range 10 {
		if lim.Allow() {
			allowed++
		} else {
			dropped++
		}
	}
	fmt.Println("10 at once: allowed", allowed, "dropped", dropped)

	time.Sleep(250 * time.Millisecond) // 2.5 tokens come back
	allowed = 0
	for range 10 {
		if lim.Allow() {
			allowed++
		}
	}
	fmt.Println("250ms later, 10 at once: allowed", allowed)
}

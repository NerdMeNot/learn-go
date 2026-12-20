// A rule that has finished: what After returns, and what a loop does with it.
package main

import (
	"fmt"
	"time"

	"github.com/teambition/rrule-go"
)

func main() {
	r, err := rrule.NewRRule(rrule.ROption{
		Freq:    rrule.DAILY,
		Count:   2,
		Dtstart: time.Date(2026, 3, 6, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		panic(err)
	}

	now := time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)
	first := r.After(now, false)
	fmt.Println("first: ", first)

	second := r.After(first, false)
	fmt.Println("second:", second, "IsZero:", second.IsZero())

	// A scheduler would sleep until "second". How long is that?
	fmt.Println("wait:  ", second.Sub(first))

	// The check a loop needs.
	if second.IsZero() {
		fmt.Println("rule finished, stop scheduling")
	}
}

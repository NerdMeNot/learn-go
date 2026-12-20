package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/jinzhu/now"
)

const layout = "Mon 2 Jan 15:04 MST"

func main() {
	havana, err := time.LoadLocation("America/Havana")
	if err != nil {
		panic(err)
	}
	// Cuba puts the clocks forward at midnight: on 8 March 2026, 00:00 jumps straight to 01:00.
	fmt.Println("plain Go, midnight on Sun 8 Mar:", time.Date(2026, time.March, 8, 0, 0, 0, 0, havana).Format(layout))

	sunday := time.Date(2026, time.March, 8, 12, 0, 0, 0, havana)
	monday := sunday.AddDate(0, 0, 1)
	for _, t := range []time.Time{sunday, monday} {
		n := now.With(t)
		fmt.Println()
		fmt.Println("it is              ", t.Format(layout))
		fmt.Println("BeginningOfDay     ", n.BeginningOfDay().Format(layout))
		fmt.Println("BeginningOfWeek    ", n.BeginningOfWeek().Format(layout))
	}

	// Doing the date sums at noon never lands in the missing hour.
	fmt.Println()
	fmt.Println("noon on Monday, back to Sunday:", monday.AddDate(0, 0, -int(monday.Weekday())).Format(layout))
}

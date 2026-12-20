package main

import (
	"fmt"
	"time"
)

func main() {
	// A Friday evening, in UTC.
	t := time.Date(2026, time.November, 27, 23, 30, 0, 0, time.UTC)

	for _, name := range []string{"America/New_York", "Asia/Kolkata"} {
		loc, err := time.LoadLocation(name)
		if err != nil {
			fmt.Println(err)
			return
		}
		local := t.In(loc)
		fmt.Println(local.Weekday(), local.Hour(), local.Minute(), name)
		fmt.Println("is it Saturday there?", local.Weekday() == time.Saturday)
	}
}

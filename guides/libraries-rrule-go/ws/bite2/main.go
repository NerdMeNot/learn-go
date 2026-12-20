// DTSTART is more than a start date: it decides which weeks count and which minute runs.
package main

import (
	"fmt"
	"time"

	"github.com/teambition/rrule-go"
)

func next(spec string, start time.Time, n int) []string {
	opt, err := rrule.StrToROption(spec)
	if err != nil {
		panic(err)
	}
	opt.Dtstart = start
	r, err := rrule.NewRRule(*opt)
	if err != nil {
		panic(err)
	}
	var out []string
	t := start.Add(-time.Second)
	for range n {
		t = r.After(t, false)
		out = append(out, t.Format("Mon 2 Jan 15:04:05"))
	}
	return out
}

func main() {
	// "Every other Friday", started on two different Fridays.
	every := "FREQ=WEEKLY;INTERVAL=2;BYDAY=FR"
	fmt.Println("started 6 Mar: ", next(every, time.Date(2026, 3, 6, 9, 0, 0, 0, time.UTC), 3))
	fmt.Println("started 13 Mar:", next(every, time.Date(2026, 3, 13, 9, 0, 0, 0, time.UTC), 3))

	// "Every day at 14:00", but DTSTART was written as 09:17:42.
	daily := "FREQ=DAILY;BYHOUR=14"
	fmt.Println("BYHOUR=14:         ", next(daily, time.Date(2026, 3, 6, 9, 17, 42, 0, time.UTC), 2))
	fmt.Println("BYHOUR, BYMINUTE=0:", next(daily+";BYMINUTE=0;BYSECOND=0", time.Date(2026, 3, 6, 9, 17, 42, 0, time.UTC), 2))
}

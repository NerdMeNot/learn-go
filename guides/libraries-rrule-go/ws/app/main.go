// A calendar rule says "second Tuesday of the month at 09:00". rrule-go lists the dates.
package main

import (
	"fmt"
	"time"

	"github.com/teambition/rrule-go"
)

func main() {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}

	// The rule is the same text Google Calendar and .ics files use.
	opt, err := rrule.StrToROption("FREQ=MONTHLY;BYDAY=2TU")
	if err != nil {
		panic(err)
	}
	opt.Dtstart = time.Date(2026, 3, 1, 9, 0, 0, 0, ny)
	r, err := rrule.NewRRule(*opt)
	if err != nil {
		panic(err)
	}

	// After gives one date: the next run. That is all a scheduler loop needs.
	t := time.Date(2026, 3, 6, 12, 0, 0, 0, ny)
	for range 4 {
		t = r.After(t, false)
		fmt.Println(t.Format("Mon 2 Jan 2006 15:04 MST"))
	}

	// A misspelt rule is an error, not a schedule that never runs.
	_, err = rrule.StrToROption("FREQ=MONTHLY;BYDAY=2TUE")
	fmt.Println("error:", err)
}

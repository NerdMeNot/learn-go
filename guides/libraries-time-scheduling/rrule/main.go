// Recurrence rules, as iCalendar defines them, with teambition/rrule-go:
// schedules a cron line cannot say.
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
	start := time.Date(2026, 3, 1, 9, 0, 0, 0, ny)
	for _, rule := range []struct{ name, spec string }{
		{"second Tuesday of the month", "FREQ=MONTHLY;BYDAY=2TU"},
		{"last weekday of the month", "FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1"},
		{"every other Friday", "FREQ=WEEKLY;INTERVAL=2;BYDAY=FR"},
		{"daily at 02:30", "FREQ=DAILY;BYHOUR=2;BYMINUTE=30"},
	} {
		opt, err := rrule.StrToROption(rule.spec)
		if err != nil {
			panic(err)
		}
		opt.Dtstart = start
		r, err := rrule.NewRRule(*opt)
		if err != nil {
			panic(err)
		}
		// The next four after 6 March; After gives one, for the timer of a real scheduler.
		from := time.Date(2026, 3, 6, 12, 0, 0, 0, ny)
		fmt.Printf("%-28s", rule.name)
		t := from
		for range 4 {
			t = r.After(t, false)
			fmt.Print("  ", t.Format("Mon Jan 2 15:04 MST"))
		}
		fmt.Println()
	}

	// A typo is an error, not a schedule that never runs.
	_, err = rrule.StrToROption("FREQ=MONTHLY;BYDAY=2TUE")
	fmt.Println("BYDAY=2TUE:", err)
}

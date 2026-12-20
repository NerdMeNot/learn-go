// Date arithmetic with the time package, and the places it surprises people.
package main

import (
	"fmt"
	"time"
)

func main() {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}

	// Parsing: a layout without a zone gives UTC unless you say where the time is.
	const layout = "2006-01-02 15:04"
	a, _ := time.Parse(layout, "2026-03-09 09:00")
	b, _ := time.ParseInLocation(layout, "2026-03-09 09:00", ny)
	fmt.Println("Parse:          ", a)
	fmt.Println("ParseInLocation:", b)
	fmt.Println("formatted:      ", b.Format("Monday 2 January 2006, 3:04 PM MST"), "/", b.Format(time.RFC3339))
	year, week := b.ISOWeek()
	fmt.Println("ISO week:       ", year, week, b.Weekday())

	// Months: AddDate normalises, so January 31 plus one month is in March.
	jan31 := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println("Jan 31 + 1 month:", jan31.AddDate(0, 1, 0).Format("Jan 2"))
	// Day 0 of a month is the last day of the month before it.
	fmt.Println("end of February: ", time.Date(2026, time.March, 0, 0, 0, 0, 0, time.UTC).Format("Jan 2"))

	// A day is not always 24 hours: clocks go forward in New York on 8 March 2026.
	sat := time.Date(2026, 3, 7, 9, 0, 0, 0, ny)
	fmt.Println("Sat 09:00 + 24h:        ", sat.Add(24*time.Hour).Format("Mon 15:04 MST"))
	fmt.Println("Sat 09:00 + AddDate(1): ", sat.AddDate(0, 0, 1).Format("Mon 15:04 MST"))
	sunMidnight := time.Date(2026, 3, 8, 0, 0, 0, 0, ny)
	monMidnight := time.Date(2026, 3, 9, 0, 0, 0, 0, ny)
	d := monMidnight.Sub(sunMidnight)
	fmt.Println("Sun to Mon:", d, "-> whole days by hours/24:", int(d.Hours()/24))

	// Truncate works on absolute time, not on the wall clock.
	fmt.Println("Truncate(24h) of", b.Format("Jan 2 15:04 MST"), "->", b.Truncate(24*time.Hour).Format("Jan 2 15:04 MST"))
	fmt.Println("local midnight:", time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, ny).Format("Jan 2 15:04 MST"))
}

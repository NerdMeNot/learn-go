package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/jinzhu/now"
)

const layout = "15:04:05.999999999 MST"

// startOfHour takes the minutes, seconds and nanoseconds off the time itself,
// so it never asks the clock on the wall which of two moments it means.
func startOfHour(t time.Time) time.Time {
	past := time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second + time.Duration(t.Nanosecond())
	return t.Add(-past)
}

func main() {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		panic(err)
	}
	// At 02:00 BST on 25 October 2026 the clocks go back to 01:00 GMT, so 01:xx happens twice.
	// This is the first 01:30, the one on British Summer Time.
	t := time.Date(2026, time.October, 25, 0, 30, 0, 0, time.UTC).In(london)
	n := now.With(t)

	fmt.Println("the time             ", t.Format(layout))
	fmt.Println("BeginningOfHour      ", n.BeginningOfHour().Format(layout))
	fmt.Println("EndOfHour            ", n.EndOfHour().Format(layout))
	fmt.Println("BeginningOfHour is before the time:", !n.BeginningOfHour().After(t))
	fmt.Println("Truncate(time.Hour)  ", t.Truncate(time.Hour).Format(layout))
	fmt.Println("startOfHour          ", startOfHour(t).Format(layout))

	// Truncate counts from the start of time in UTC, so it only works in zones on a whole hour.
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		panic(err)
	}
	k := time.Date(2026, time.October, 25, 10, 20, 0, 0, kolkata)
	fmt.Println()
	fmt.Println("Kolkata, the time    ", k.Format(layout))
	fmt.Println("BeginningOfHour      ", now.With(k).BeginningOfHour().Format(layout))
	fmt.Println("Truncate(time.Hour)  ", k.Truncate(time.Hour).Format(layout))
	fmt.Println("startOfHour          ", startOfHour(k).Format(layout))
}

package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/jinzhu/now"
)

const layout = "Mon 2 Jan 15:04:05.999999999"

func main() {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		panic(err)
	}
	t := time.Date(2026, time.December, 18, 15, 4, 5, 0, london)
	n := now.With(t)

	fmt.Println("it is            ", t.Format(layout))
	fmt.Println("start of day     ", n.BeginningOfDay().Format(layout))
	fmt.Println("start of week    ", n.BeginningOfWeek().Format(layout))
	monday := &now.Config{WeekStartDay: time.Monday}
	fmt.Println("... Monday weeks ", monday.With(t).BeginningOfWeek().Format(layout))
	fmt.Println("end of month     ", n.EndOfMonth().Format(layout))
	fmt.Println("quarter", n.Quarter(), "starts ", n.BeginningOfQuarter().Format(layout))
	fmt.Println("Monday()         ", n.Monday().Format(layout))
	fmt.Println("Sunday()         ", n.Sunday().Format(layout))

	// The same end of month, with only the standard library.
	y, m, _ := t.Date()
	plain := time.Date(y, m+1, 1, 0, 0, 0, 0, t.Location()).Add(-time.Nanosecond)
	fmt.Println("plain Go agrees on the end of the month:", plain.Equal(n.EndOfMonth()))
}

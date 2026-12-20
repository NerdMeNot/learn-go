// A calendar with no working days: what does WorkdaysFrom do?
package main

import (
	"fmt"
	"time"

	"github.com/rickar/cal/v2"
)

func main() {
	c := cal.NewBusinessCalendar()
	for day := time.Sunday; day <= time.Saturday; day++ {
		c.SetWorkday(day, false)
	}
	monday := time.Date(2027, time.January, 4, 0, 0, 0, 0, time.UTC)

	// The guard: is there any workday in the next fortnight at all?
	if c.WorkdaysInRange(monday, monday.AddDate(0, 0, 14)) == 0 {
		fmt.Println("guard: no workday in the next 14 days, not calling WorkdaysFrom")
	}

	done := make(chan time.Time)
	go func() { done <- c.WorkdaysFrom(monday, 1) }()

	select {
	case next := <-done:
		fmt.Println("next workday:", next.Format("Mon 2 Jan"))
	case <-time.After(2 * time.Second):
		fmt.Println("WorkdaysFrom(monday, 1): still looking after 2 seconds")
	}
}

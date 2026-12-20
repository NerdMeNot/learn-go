// IsHoliday answers twice: is this the actual day, and is this the day it is observed?
package main

import (
	"fmt"
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/us"
)

func main() {
	c := cal.NewBusinessCalendar()
	c.AddHoliday(us.Holidays...)

	fmt.Println("             actual  observed  IsWorkday")
	for day := 23; day <= 27; day++ {
		d := time.Date(2027, time.December, day, 0, 0, 0, 0, time.UTC)
		actual, observed, _ := c.IsHoliday(d)
		fmt.Printf("%s  %-6t  %-8t  %t\n", d.Format("Mon 2 Jan"), actual, observed, c.IsWorkday(d))
	}

	// "Is this day a holiday?", asked with the first answer only.
	weekdays, offByFirst, offByBoth := 0, 0, 0
	for d := time.Date(2027, time.December, 1, 0, 0, 0, 0, time.UTC); d.Month() == time.December; d = d.AddDate(0, 0, 1) {
		if cal.IsWeekend(d) {
			continue
		}
		weekdays++
		actual, observed, _ := c.IsHoliday(d)
		if actual {
			offByFirst++
		}
		if actual || observed {
			offByBoth++
		}
	}
	fmt.Println()
	fmt.Println("weekdays in December 2027:", weekdays)
	fmt.Println("holidays on a weekday, going by the first answer:", offByFirst)
	fmt.Println("holidays on a weekday, going by either answer:", offByBoth)
}

// Christmas Day 2027 is a Saturday. Who gets which weekday off, and when is a five-day job done?
package main

import (
	"fmt"
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/de"
	"github.com/rickar/cal/v2/gb"
	"github.com/rickar/cal/v2/us"
)

func main() {
	countries := []struct {
		name     string
		holidays []*cal.Holiday
	}{
		{"United Kingdom", gb.Holidays},
		{"United States", us.Holidays},
		{"Germany", de.Holidays},
	}

	from := time.Date(2027, time.December, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2027, time.December, 31, 0, 0, 0, 0, time.UTC)
	wednesday := time.Date(2027, time.December, 22, 0, 0, 0, 0, time.UTC)

	for _, country := range countries {
		c := cal.NewBusinessCalendar()
		c.AddHoliday(country.holidays...)

		fmt.Println(country.name)
		for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
			_, observed, holiday := c.IsHoliday(day)
			if observed && !cal.IsWeekend(day) {
				fmt.Printf("  %s off: %s\n", day.Format("Mon 2 Jan"), holiday.Name)
			}
		}
		fmt.Println("  workdays from 20 to 31 Dec:", c.WorkdaysInRange(from, to))
		fmt.Println("  five workdays after Wed 22 Dec:", c.WorkdaysFrom(wednesday, 5).Format("Mon 2 Jan"))
	}
}

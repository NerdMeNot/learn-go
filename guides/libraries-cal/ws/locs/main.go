// A calendar tied to a location compares *time.Location values with ==.
package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/gb"
)

func main() {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		panic(err)
	}

	c := cal.NewBusinessCalendar()
	c.Locations = []*time.Location{london}
	c.AddHoliday(gb.Holidays...)

	check := func(label string, day time.Time) {
		_, observed, holiday := c.IsHoliday(day)
		name := "-"
		if holiday != nil {
			name = holiday.Name
		}
		fmt.Printf("%-34s holiday=%-5t %-14s IsWorkday=%t\n", label, observed, name, c.IsWorkday(day))
	}

	christmas := time.Date(2026, time.December, 25, 12, 0, 0, 0, london)
	check("the location the calendar holds", christmas)

	// Same name, loaded a second time: the same zone, a different pointer.
	again, _ := time.LoadLocation("Europe/London")
	check("Europe/London, loaded again", christmas.In(again))
	fmt.Println("  same pointer?", london == again)

	check("the same moment, as UTC", christmas.UTC())
}

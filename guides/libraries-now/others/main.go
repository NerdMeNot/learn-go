package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/dustin/go-humanize"
	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/gb"
)

func main() {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		panic(err)
	}

	// cal: which days count as working days, once you tell it the country's holidays.
	c := cal.NewBusinessCalendar()
	c.AddHoliday(gb.ChristmasDay, gb.BoxingDay, gb.NewYear)
	start := time.Date(2026, time.December, 23, 9, 0, 0, 0, london)
	fmt.Println("three working days after", start.Format("Mon 2 Jan"), "is", c.WorkdaysFrom(start, 3).Format("Mon 2 Jan"))
	fmt.Println("Mon 28 Dec is a working day:", c.IsWorkday(time.Date(2026, time.December, 28, 9, 0, 0, 0, london)))

	// go-humanize: a duration said the way a person says it.
	then := time.Date(2026, time.December, 18, 12, 0, 0, 0, london)
	base := time.Date(2026, time.December, 18, 15, 4, 5, 0, london)
	fmt.Println(humanize.RelTime(then, base, "ago", "from now"))
	fmt.Println(humanize.RelTime(base.AddDate(0, 0, 4), base, "ago", "from now"))
}

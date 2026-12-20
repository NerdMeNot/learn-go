// A holiday is a struct: here is one the library has never heard of.
package main

import (
	"fmt"
	"time"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/gb"
)

func main() {
	summerFriday := &cal.Holiday{
		Name:    "Company summer Friday",
		Type:    cal.ObservanceOther,
		Month:   time.July,
		Weekday: time.Friday,
		Offset:  -1, // the last Friday of July
		Func:    cal.CalcWeekdayOffset,
	}

	c := cal.NewBusinessCalendar()
	c.AddHoliday(gb.Holidays...)
	c.AddHoliday(summerFriday)

	for year := 2027; year <= 2029; year++ {
		actual, _ := summerFriday.Calc(year)
		fmt.Println(year, actual.Format("Mon 2 Jan"), "workday?", c.IsWorkday(actual))
	}
}

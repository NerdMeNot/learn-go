// Three questions with more than one reasonable answer: what's a month after 31 January,
// what's a day after 9am when the clocks change overnight, and what date is 05/06/2027?
package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/dromara/carbon/v2"
)

func main() {
	jan31 := carbon.Parse("2027-01-31")
	std := time.Date(2027, time.January, 31, 0, 0, 0, 0, time.UTC)

	fmt.Println("31 January, plus one month")
	fmt.Println("  time.AddDate(0, 1, 0)        ", std.AddDate(0, 1, 0).Format("2 January"))
	fmt.Println("  carbon AddMonth()            ", jan31.AddMonth().Format("j F"))
	fmt.Println("  carbon AddMonthNoOverflow()  ", jan31.AddMonthNoOverflow().Format("j F"))

	// In London the clocks go forward in the early hours of Sunday 28 March 2027.
	reminder := carbon.Parse("2027-03-27 09:00:00", "Europe/London")

	fmt.Println("\na 9am reminder, sent again tomorrow")
	fmt.Println("  today        ", reminder.Format("D j M, H:i Z"))
	fmt.Println("  AddHours(24) ", reminder.AddHours(24).Format("D j M, H:i Z"))
	fmt.Println("  AddDay()     ", reminder.AddDay().Format("D j M, H:i Z"))

	fmt.Println("\nwhat date is 05/06/2027?")
	fmt.Println("  carbon.Parse                ", carbon.Parse("05/06/2027").Format("j F Y"))
	fmt.Println("  carbon.ParseByFormat, d/m/Y ", carbon.ParseByFormat("05/06/2027", "d/m/Y").Format("j F Y"))
}

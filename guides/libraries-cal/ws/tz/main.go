// Holiday.Calc returns midnight in cal.DefaultLoc, which starts out as the machine's time zone.
package main

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/rickar/cal/v2"
	"github.com/rickar/cal/v2/gb"
)

func main() {
	wanted := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	fmt.Println("looking for:", wanted.Format(time.RFC3339))

	actual, _ := gb.ChristmasDay.Calc(2026)
	fmt.Println("Calc gives: ", actual.Format(time.RFC3339), "equal:", actual.Equal(wanted))

	cal.DefaultLoc = time.UTC
	actual, _ = gb.ChristmasDay.Calc(2026)
	fmt.Println("DefaultLoc = UTC:", actual.Format(time.RFC3339), "equal:", actual.Equal(wanted))
}

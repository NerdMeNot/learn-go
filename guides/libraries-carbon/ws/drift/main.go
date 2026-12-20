// A subscription that started on 31 January. When is it billed for the rest of the year?
package main

import (
	"fmt"

	"github.com/dromara/carbon/v2"
)

func main() {
	start := carbon.Parse("2027-01-31")

	fmt.Println("month  from the last bill  from the start date")
	last := start
	for n := 1; n <= 6; n++ {
		last = last.AddMonthNoOverflow()
		fmt.Printf("%3d    %-18s  %s\n", n, last.Format("j F"), start.AddMonthsNoOverflow(n).Format("j F"))
	}
}

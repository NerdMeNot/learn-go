// Is this trial over? Four end dates from a database column, all of them meant to be
// in the past.
package main

import (
	"fmt"

	"github.com/dromara/carbon/v2"
)

func main() {
	for _, ends := range []string{"2025-06-30", "30/06/2025", "2025-06-31", ""} {
		c := carbon.Parse(ends)

		access := "allowed"
		if c.IsPast() {
			access = "denied"
		}
		fmt.Printf("%-12q IsPast: %-5v  access %-7s  IsValid: %-5v  Error: %v\n",
			ends, c.IsPast(), access, c.IsValid(), c.Error)
	}
}

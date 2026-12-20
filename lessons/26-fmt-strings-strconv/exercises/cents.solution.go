package money

import "fmt"

// Cents is an amount of money in cents.
type Cents int64

// String formats c as dollars: 1205 is "$12.05", 5 is "$0.05", -50 is
// "-$0.50". Careful: formatting c itself with %v calls String again, so
// format plain int64 values.
func (c Cents) String() string {
	n := int64(c) // a plain int64 has no String method
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	return fmt.Sprintf("%s$%d.%02d", sign, n/100, n%100)
}

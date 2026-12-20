// Is 2.50 the same as 2.5? Depends how you ask.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	a := decimal.RequireFromString("2.5")
	b := decimal.RequireFromString("2.5")
	c := decimal.RequireFromString("2.50")

	fmt.Println("a == b:       ", a == b)
	fmt.Println("a.Equal(b):   ", a.Equal(b))
	fmt.Println("a.Equal(c):   ", a.Equal(c))
	fmt.Println("exponents:    ", a.Exponent(), c.Exponent())

	stock := map[decimal.Decimal]string{a: "found"}
	_, ok := stock[b]
	fmt.Println("map lookup with b:", ok)
}

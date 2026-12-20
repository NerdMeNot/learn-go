// Splitting a 100.00 bill three ways.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	bill := decimal.RequireFromString("100.00")
	people := decimal.NewFromInt(3)

	share := bill.Div(people)
	fmt.Println("one share:      ", share)
	fmt.Println("three shares:   ", share.Mul(people))

	rounded := share.Round(2)
	paid := rounded.Mul(people)
	fmt.Println("rounded share:  ", rounded)
	fmt.Println("three of those: ", paid)
	fmt.Println("missing:        ", bill.Sub(paid))

	// The last person pays whatever is left.
	last := bill.Sub(rounded.Mul(decimal.NewFromInt(2)))
	fmt.Println("shares:          ", rounded, rounded, last)
}

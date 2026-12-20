// Ten dimes, a third times three, and a basket with tax, in float64 and in decimal.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	// Ten dimes: should be exactly one pound.
	var f float64
	d := decimal.Zero
	dime := decimal.RequireFromString("0.10")
	for range 10 {
		f += 0.10
		d = d.Add(dime)
	}
	fmt.Println("float64:", f, f == 1.0)
	fmt.Println("decimal:", d, d.Equal(decimal.NewFromInt(1)))

	// A third, times three.
	three := decimal.NewFromInt(3)
	third := decimal.NewFromInt(1).Div(three)
	fmt.Println("1/3:", third)
	fmt.Println("1/3 * 3:", third.Mul(three))

	// A basket: three at 19.99, plus 8.875% tax.
	price := decimal.RequireFromString("19.99")
	subtotal := price.Mul(decimal.NewFromInt(3))
	tax := subtotal.Mul(decimal.RequireFromString("0.08875"))
	total := subtotal.Add(tax)
	fmt.Println("subtotal:", subtotal)
	fmt.Println("tax:", tax)
	fmt.Println("total:", total, "->", total.Round(2))

	// Printing a price.
	coffee := decimal.RequireFromString("2.50")
	fmt.Println("coffee:", coffee, coffee.StringFixed(2))
}

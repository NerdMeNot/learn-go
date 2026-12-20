// New takes an exponent, not a number of places, and String can print E+2.
package main

import (
	"fmt"

	"github.com/cockroachdb/apd/v3"
)

func main() {
	// 19.99 is 1999 with the point two places from the right: exponent -2.
	wrong := apd.New(1999, 2)
	right := apd.New(1999, -2)
	fmt.Println("New(1999, 2): ", wrong, "|", wrong.Text('f'))
	fmt.Println("New(1999, -2):", right, "|", right.Text('f'))

	// Reduce strips trailing zeros, which is how 100.00 becomes 1E+2.
	hundred, _, err := apd.NewFromString("100.00")
	if err != nil {
		panic(err)
	}
	reduced := new(apd.Decimal)
	reduced.Reduce(hundred)
	fmt.Println("100.00 reduced:", reduced, "|", reduced.Text('f'))

	// Quantize puts the two places back.
	ctx := apd.BaseContext.WithPrecision(12)
	if _, err := ctx.Quantize(reduced, reduced, -2); err != nil {
		panic(err)
	}
	fmt.Println("and quantized: ", reduced)
}

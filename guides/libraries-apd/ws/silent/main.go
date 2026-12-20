// Precision counts digits, and a context rounds without complaint unless you trap it.
package main

import (
	"fmt"

	"github.com/cockroachdb/apd/v3"
)

func main() {
	balance, _, err := apd.NewFromString("1234.56")
	if err != nil {
		panic(err)
	}
	penny := apd.New(1, -2)
	out := new(apd.Decimal)

	// "Four digits, that's pennies", someone thinks.
	pennies := apd.BaseContext.WithPrecision(4)
	cond, err := pennies.Add(out, balance, penny)
	fmt.Printf("1234.56 + 0.01 = %s | flags: [%s] | err: %v\n", out, cond, err)

	// The same context, told to treat a rounded result as an error.
	careful := *pennies
	careful.Traps |= apd.Inexact | apd.Rounded
	cond, err = careful.Add(out, balance, penny)
	fmt.Printf("with traps:      %s | flags: [%s] | err: %v\n", out, cond, err)

	// Twelve digits has room. Two places are then a Quantize away.
	roomy := apd.BaseContext.WithPrecision(12)
	cond, err = roomy.Add(out, balance, penny)
	fmt.Printf("precision 12:    %s | flags: [%s] | err: %v\n", out, cond, err)
}

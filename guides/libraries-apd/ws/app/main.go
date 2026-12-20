// Ten dimes, a third, and a basket with tax: what apd tells you after each sum.
package main

import (
	"fmt"
	"log"

	"github.com/cockroachdb/apd/v3"
)

func main() {
	// Twelve digits in total is plenty for a shop. The context is where
	// the arithmetic lives, so we make one first.
	ctx := apd.BaseContext.WithPrecision(12)

	// Ten dimes. New(10, -2) is 10 x 10^-2, which is 0.10.
	dime := apd.New(10, -2)
	dimes := apd.New(0, 0)
	for range 10 {
		if _, err := ctx.Add(dimes, dimes, dime); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("ten dimes:", dimes, "| equals 1:", dimes.Cmp(apd.New(1, 0)) == 0)

	// A third, to five digits. The first return value says what happened.
	five := apd.BaseContext.WithPrecision(5)
	third := new(apd.Decimal)
	cond, err := five.Quo(third, apd.New(1, 0), apd.New(3, 0))
	fmt.Println("1/3:", third, "| inexact:", cond.Inexact(), "| rounded:", cond.Rounded(), "| err:", err)

	// The same sum, with "inexact" turned into an error.
	strict := *five
	strict.Traps |= apd.Inexact
	_, err = strict.Quo(third, apd.New(1, 0), apd.New(3, 0))
	fmt.Println("1/3 with the Inexact trap on:", third, "| err:", err)

	// A basket: three coffees at 19.99, with 8.875% tax, rounded to pennies.
	price, _, err := apd.NewFromString("19.99")
	if err != nil {
		log.Fatal(err)
	}
	rate, _, err := apd.NewFromString("0.08875")
	if err != nil {
		log.Fatal(err)
	}

	// ErrDecimal runs a chain of sums and keeps the first error for one check at the end.
	ed := apd.MakeErrDecimal(ctx)
	subtotal := ed.Mul(new(apd.Decimal), price, apd.New(3, 0))
	tax := ed.Mul(new(apd.Decimal), subtotal, rate)
	fmt.Println("subtotal:", subtotal, "| tax before rounding:", tax)

	// Quantize says "this many places", here 2 (an exponent of -2).
	cond, err = ctx.Quantize(tax, tax, -2)
	if err != nil {
		log.Fatal(err)
	}
	total := ed.Add(new(apd.Decimal), subtotal, tax)
	if err := ed.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("tax rounded:", tax, "| rounded:", cond.Rounded(), "| total:", total)
}

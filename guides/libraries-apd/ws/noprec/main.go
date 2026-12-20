// The base context has no precision, and Quo and Quantize both need one.
package main

import (
	"fmt"

	"github.com/cockroachdb/apd/v3"
)

func show(label string, d *apd.Decimal, cond apd.Condition, err error) {
	fmt.Printf("%-34s %-6s flags: [%s]  err: %v\n", label, d, cond, err)
}

func main() {
	one, three := apd.New(1, 0), apd.New(3, 0)
	price, _, err := apd.NewFromString("2.50")
	if err != nil {
		panic(err)
	}
	out := new(apd.Decimal)

	cond, err := apd.BaseContext.Quo(out, one, three)
	show("BaseContext, 1/3:", out, cond, err)

	cond, err = apd.BaseContext.Quantize(out, price, -2)
	show("BaseContext, 2.50 to 2 places:", out, cond, err)

	// 2.50 has three digits, so two is not enough room for it.
	cond, err = apd.BaseContext.WithPrecision(2).Quantize(out, price, -2)
	show("Precision 2, 2.50 to 2 places:", out, cond, err)

	cond, err = apd.BaseContext.WithPrecision(12).Quantize(out, price, -2)
	show("Precision 12, 2.50 to 2 places:", out, cond, err)
}

// What NewFromString lets through: four prices from a web form.
package main

import (
	"fmt"

	"github.com/cockroachdb/apd/v3"
)

var ctx = apd.BaseContext.WithPrecision(12)

// checkErrorOnly is what most of us write first.
func checkErrorOnly(s string) string {
	d, _, err := apd.NewFromString(s)
	if err != nil {
		return fmt.Sprintf("rejected (%v), d == nil: %t", err, d == nil)
	}
	total := new(apd.Decimal)
	if _, err := ctx.Mul(total, d, apd.New(3, 0)); err != nil {
		return "multiply failed: " + err.Error()
	}
	return "accepted, three of them cost " + total.String()
}

// checkForm also asks whether the number is a number.
func checkForm(s string) string {
	d, _, err := apd.NewFromString(s)
	if err != nil {
		return "rejected"
	}
	if d.Form != apd.Finite {
		return "rejected, form is " + d.Form.String()
	}
	return "accepted"
}

func main() {
	for _, s := range []string{"19.99", "1,50", "NaN", "Infinity"} {
		fmt.Printf("%q\n  error only: %s\n  and Form:   %s\n", s, checkErrorOnly(s), checkForm(s))
	}
}

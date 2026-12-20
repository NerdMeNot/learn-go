// The eight ways to round, on halves and on two prices that are almost halves.
package main

import (
	"fmt"

	"github.com/cockroachdb/apd/v3"
)

func main() {
	modes := []apd.Rounder{
		apd.RoundDown, apd.RoundUp, apd.RoundHalfUp, apd.RoundHalfDown,
		apd.RoundHalfEven, apd.RoundCeiling, apd.RoundFloor, apd.Round05Up,
	}
	whole := []string{"0.5", "1.5", "2.5", "-2.5"}
	cents := []string{"2.665", "2.675"}

	fmt.Printf("%-10s", "")
	for _, s := range whole {
		fmt.Printf(" %6s", s)
	}
	for _, s := range cents {
		fmt.Printf(" %6s", s)
	}
	fmt.Println()

	for _, m := range modes {
		ctx := apd.BaseContext.WithPrecision(12)
		ctx.Rounding = m
		fmt.Printf("%-10s", m)
		for _, s := range whole {
			fmt.Printf(" %6s", quantize(ctx, s, 0))
		}
		for _, s := range cents {
			fmt.Printf(" %6s", quantize(ctx, s, -2))
		}
		fmt.Println()
	}
}

func quantize(ctx *apd.Context, s string, exp int32) string {
	d, _, err := ctx.NewFromString(s)
	if err != nil {
		panic(err)
	}
	if _, err := ctx.Quantize(d, d, exp); err != nil {
		panic(err)
	}
	return d.String()
}

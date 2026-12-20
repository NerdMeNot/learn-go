// Halves: Round and RoundBank disagree about where they go.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	fmt.Println("value   Round(0)  RoundBank(0)")
	for _, s := range []string{"0.5", "1.5", "2.5", "-2.5"} {
		d := decimal.RequireFromString(s)
		fmt.Printf("%-7s %-9v %v\n", s, d.Round(0), d.RoundBank(0))
	}

	fmt.Println()
	fmt.Println("value   Round(2)  RoundBank(2)")
	for _, s := range []string{"2.665", "2.675"} {
		d := decimal.RequireFromString(s)
		fmt.Printf("%-7s %-9v %v\n", s, d.Round(2), d.RoundBank(2))
	}
}

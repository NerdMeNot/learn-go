// Adding up a basket, big.Int style.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	prices := []string{"19.99", "4.50", "2.50"}

	total := decimal.Zero
	for _, p := range prices {
		total.Add(decimal.RequireFromString(p))
	}
	fmt.Println("total after the loop:", total)

	total = decimal.Zero
	for _, p := range prices {
		total = total.Add(decimal.RequireFromString(p))
	}
	fmt.Println("with total = total.Add:", total)
}

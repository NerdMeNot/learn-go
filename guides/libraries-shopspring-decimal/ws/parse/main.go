// Prices typed into a form, parsed with the error thrown away.
package main

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func main() {
	for _, typed := range []string{"12.50", "12,50", "$12.50", ""} {
		price, err := decimal.NewFromString(typed)

		note := "charged"
		if price.IsZero() {
			note = "FREE"
		}
		fmt.Printf("%-8q price %-5v %-7s err: %v\n", typed, price, note, err)
	}
}

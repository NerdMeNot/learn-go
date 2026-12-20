// Things Amount does that a plain decimal doesn't: add from nothing, divide, and share out a cent.
package main

import (
	"fmt"
	"log"

	"github.com/bojanz/currency"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	// The zero Amount has no currency, and Add lets it become whatever it's added to.
	var total currency.Amount
	for _, price := range []string{"19.99", "4.50", "2.50"} {
		total = must(total.Add(must(currency.NewAmount(price, "GBP"))))
	}
	fmt.Println("total from the zero value:", total)

	bill := must(currency.NewAmount("100.00", "GBP"))
	third := must(bill.Div("3"))
	sum := must(must(third.Add(third)).Add(third))
	fmt.Println("\nDiv by 3:        ", third)
	fmt.Println("three of those:  ", sum, "| rounded:", sum.Round())
	fmt.Println("Split(3):        ", must(bill.Split(3)))

	fmt.Println("\n5 pence, Split(3):    ", must(must(currency.NewAmount("0.05", "GBP")).Split(3)))
	fmt.Println("100.00, Allocate(70, 20, 10):", must(bill.Allocate(70, 20, 10)))

	half := must(currency.NewAmount("2.665", "GBP"))
	fmt.Println("\n2.665 rounded half up:  ", half.Round())
	fmt.Println("2.665 rounded half even:", half.RoundTo(2, currency.RoundHalfEven))
}

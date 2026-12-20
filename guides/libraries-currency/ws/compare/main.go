// Two amounts that are the same number, and two that are in different currencies.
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
	a := must(currency.NewAmount("2.5", "USD"))
	b := must(currency.NewAmount("2.50", "USD"))
	fmt.Println("a == b:     ", a == b)
	fmt.Println("a.Equal(b): ", a.Equal(b))
	fmt.Println("numbers:    ", a.Number(), b.Number())

	seen := map[currency.Amount]bool{a: true}
	fmt.Println("map lookup: ", seen[b])

	cheap := must(currency.NewAmount("5", "USD"))
	dear := must(currency.NewAmount("19.99", "EUR"))
	c, err := dear.Cmp(cheap)
	fmt.Println("\n19.99 EUR vs 5 USD, Cmp:", c, "err:", err)
	fmt.Println("19.99 EUR vs 5 USD, Equal:", dear.Equal(cheap))
}

// A dinner bill in euros: multiply it, split it three ways, show it to four kinds of reader,
// and try to add it to some dollars.
package main

import (
	"errors"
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
	dinner := must(currency.NewAmount("275.98", "EUR"))
	total := must(dinner.Mul("4"))
	shares := must(total.Split(3))
	fmt.Println("total ", total)
	fmt.Println("shares", shares)

	sum := shares[0]
	for _, s := range shares[1:] {
		sum = must(sum.Add(s))
	}
	fmt.Println("shares added back up:", sum, "| equal to the total:", sum.Equal(total))

	fmt.Println()
	for _, id := range []string{"en", "fr", "de", "ja"} {
		f := currency.NewFormatter(currency.NewLocale(id))
		fmt.Printf("%-2s %q\n", id, f.Format(total))
	}

	yen := must(currency.NewAmount("1500", "JPY"))
	en := currency.NewFormatter(currency.NewLocale("en"))
	fmt.Printf("\nyen: %q\n", en.Format(yen))

	dollars := must(currency.NewAmount("5", "USD"))
	_, err := total.Add(dollars)
	var mismatch currency.MismatchError
	fmt.Println("\neuros plus dollars:", err)
	fmt.Println("a MismatchError:", errors.As(err, &mismatch))
}

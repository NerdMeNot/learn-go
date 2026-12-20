// What Format shows for an amount with more digits than the currency has.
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
	price := must(currency.NewAmount("19.99", "EUR"))
	tax := must(price.Mul("0.0825"))
	f := currency.NewFormatter(currency.NewLocale("en"))

	fmt.Println("Number():     ", tax.Number())
	fmt.Println("Format:       ", f.Format(tax))
	fmt.Println("Round, Format:", f.Format(tax.Round()))
	f.MaxDigits = currency.DefaultDigits
	fmt.Println("MaxDigits set:", f.Format(tax))

	// A currency the library doesn't know: Bitcoin, with eight fraction digits.
	currency.Register("BTC", currency.Definition{NumericCode: "0", Digits: 8, DefaultSymbol: "₿"})
	coin := must(currency.NewAmount("0.00012345", "BTC"))
	g := currency.NewFormatter(currency.NewLocale("en"))
	fmt.Println("\nBTC amount:   ", coin)
	fmt.Println("Format:       ", g.Format(coin))
	g.MaxDigits = currency.DefaultDigits
	fmt.Println("MaxDigits set:", g.Format(coin))
}

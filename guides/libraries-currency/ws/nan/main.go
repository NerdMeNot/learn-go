// Amounts built from text that isn't a number you could pay.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/bojanz/currency"
)

type Order struct {
	Price currency.Amount `json:"price"`
}

// finite is true when a has an ordinary value. Int64 reports an error for NaN and Infinity.
func finite(a currency.Amount) bool {
	_, err := a.Int64()
	return err == nil
}

func main() {
	f := currency.NewFormatter(currency.NewLocale("en"))

	for _, text := range []string{"NaN", "Infinity", "-Infinity"} {
		a, err := currency.NewAmount(text, "USD")
		fmt.Printf("NewAmount(%q): %v, err: %v, shown as %q, finite: %v\n", text, a, err, f.Format(a), finite(a))
	}

	var order Order
	err := json.Unmarshal([]byte(`{"price": {"number": "NaN", "currency": "USD"}}`), &order)
	fmt.Println("\nfrom JSON:", order.Price, "err:", err)

	five, err := currency.NewAmount("5", "USD")
	if err != nil {
		log.Fatal(err)
	}
	sum, err := five.Add(order.Price)
	fmt.Println("5 USD plus that:", sum, "err:", err)
}

// The same text read by a formatter for English, German and French.
package main

import (
	"fmt"

	"github.com/bojanz/currency"
)

func main() {
	for _, text := range []string{"12,50", "1.250"} {
		fmt.Printf("typed %q\n", text)
		for _, id := range []string{"en", "de", "fr"} {
			f := currency.NewFormatter(currency.NewLocale(id))
			amount, err := f.Parse(text, "EUR")
			fmt.Printf("  as %-2s: %-9v err: %v\n", id, amount, err)
		}
	}
}

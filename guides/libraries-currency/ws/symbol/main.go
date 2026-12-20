// Five dollars and five pesos, shown to an English reader and a Mexican one.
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
	usd := must(currency.NewAmount("5", "USD"))
	mxn := must(currency.NewAmount("5", "MXN"))

	for _, id := range []string{"en", "es-MX"} {
		f := currency.NewFormatter(currency.NewLocale(id))
		fmt.Printf("%-5s USD %q   MXN %q\n", id, f.Format(usd), f.Format(mxn))
	}

	f := currency.NewFormatter(currency.NewLocale("es-MX"))
	f.SymbolMap["USD"] = "US$"
	fmt.Printf("\nwith SymbolMap: USD %q   MXN %q\n", f.Format(usd), f.Format(mxn))
}

// £19.99 plus 20% VAT, with each of the other three libraries.
package main

import (
	"fmt"

	"github.com/bojanz/currency"
	"github.com/cockroachdb/apd/v3"
	"github.com/shopspring/decimal"
)

func main() {
	// shopspring/decimal: multiply, then say how many places to keep.
	price := decimal.RequireFromString("19.99")
	gross := price.Mul(decimal.RequireFromString("1.2"))
	fmt.Println("decimal:  ", gross.String(), "->", gross.Round(2).StringFixed(2))

	// apd: a context does the arithmetic and reports what happened to the digits.
	ctx := apd.BaseContext.WithPrecision(20)
	p, _, _ := apd.NewFromString("19.99")
	r, _, _ := apd.NewFromString("1.2")
	var g, q apd.Decimal
	if _, err := ctx.Mul(&g, p, r); err != nil {
		panic(err)
	}
	cond, err := ctx.Quantize(&q, &g, -2)
	fmt.Println("apd:      ", g.String(), "->", q.String(), "| inexact:", cond.Inexact(), "| rounded:", cond.Rounded(), "| err:", err)

	// bojanz/currency: an amount with its currency, rounded to the currency's digits.
	amount, _ := currency.NewAmount("19.99", "GBP")
	withVAT, _ := amount.Mul("1.2")
	fmt.Println("currency: ", withVAT.String(), "->", withVAT.Round().String())
	fmt.Println("currency: ", currency.NewFormatter(currency.NewLocale("en-GB")).Format(withVAT.Round()))
}

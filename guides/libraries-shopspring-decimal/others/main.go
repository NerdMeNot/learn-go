// A 100.00 bill split three ways with each of the other libraries, and 1/3 from apd.
package main

import (
	"fmt"

	"github.com/Rhymond/go-money"
	"github.com/bojanz/currency"
	"github.com/cockroachdb/apd/v3"
)

func main() {
	// apd: the context says how many digits, and reports what happened.
	ctx := apd.BaseContext.WithPrecision(10)
	var third apd.Decimal
	cond, err := ctx.Quo(&third, apd.New(1, 0), apd.New(3, 0))
	fmt.Println("apd 1/3:", third.String(), "| inexact:", cond.Inexact(), "| rounded:", cond.Rounded(), "| err:", err)

	// go-money: whole pence, and Split hands out the leftover penny.
	bill := money.New(10000, money.GBP)
	parts, err := bill.Split(3)
	fmt.Print("go-money split: ")
	for _, p := range parts {
		fmt.Print(p.Display(), " ")
	}
	fmt.Println("| err:", err)

	// currency: an amount with its currency, split the same way, and shown the French way.
	amount, _ := currency.NewAmount("100.00", "EUR")
	shares, _ := amount.Split(3)
	fmt.Print("currency split: ")
	for _, s := range shares {
		fmt.Print(s.String(), " ")
	}
	fmt.Println()
	fmt.Println("currency, fr:   ", currency.NewFormatter(currency.NewLocale("fr")).Format(shares[0]))
}

// The same 100.00 bill split three ways with apd and with each of the other libraries.
package main

import (
	"fmt"
	"strings"

	"github.com/Rhymond/go-money"
	"github.com/bojanz/currency"
	"github.com/cockroachdb/apd/v3"
	"github.com/shopspring/decimal"
)

func main() {
	// apd: round each share down to pennies, then hand the leftover to the first person.
	ctx := apd.BaseContext.WithPrecision(12)
	bill, _, _ := apd.NewFromString("100.00")
	share := new(apd.Decimal)
	ctx.Quo(share, bill, apd.New(3, 0))
	down := *ctx
	down.Rounding = apd.RoundDown
	down.Quantize(share, share, -2)
	paid := new(apd.Decimal)
	ctx.Mul(paid, share, apd.New(3, 0))
	leftover := new(apd.Decimal)
	ctx.Sub(leftover, bill, paid)
	first := new(apd.Decimal)
	ctx.Add(first, share, leftover)
	fmt.Printf("apd:         %s %s %s\n", first, share, share)

	// shopspring/decimal: DivRound gives the share, and the same leftover is yours to place.
	dBill := decimal.RequireFromString("100.00")
	dShare := dBill.DivRound(decimal.NewFromInt(3), 2)
	fmt.Printf("decimal:     %s %s %s (adds up to %s)\n", dShare, dShare, dShare, dShare.Mul(decimal.NewFromInt(3)))

	// go-money: whole pence, and Split hands out the leftover penny.
	parts, err := money.New(10000, money.GBP).Split(3)
	if err != nil {
		panic(err)
	}
	var gm []string
	for _, p := range parts {
		gm = append(gm, p.Display())
	}
	fmt.Println("go-money:   ", strings.Join(gm, " "))

	// currency: an amount with its currency, split the same way, and shown the French way.
	amount, _ := currency.NewAmount("100.00", "EUR")
	shares, _ := amount.Split(3)
	var cs []string
	for _, s := range shares {
		cs = append(cs, s.String())
	}
	fmt.Println("currency:   ", strings.Join(cs, " "))
	fmt.Println("currency fr:", currency.NewFormatter(currency.NewLocale("fr")).Format(shares[0]))
}

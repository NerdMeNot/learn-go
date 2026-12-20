// The quick example: a total, the same number in three currencies, a mismatch,
// a bill split three ways, and two pointers to the same amount.
package main

import (
	"fmt"

	"github.com/Rhymond/go-money"
)

func main() {
	price := money.New(1999, money.GBP)
	postage := money.New(450, money.GBP)
	total, err := price.Add(postage)
	fmt.Println("total:", total.Display(), "| err:", err)

	// The number you pass is the smallest unit, so 1500 means different things.
	fmt.Println("1500 GBP:", money.New(1500, money.GBP).Display())
	fmt.Println("1500 JPY:", money.New(1500, money.JPY).Display())
	fmt.Println("1500 BHD:", money.New(1500, money.BHD).Display())

	// Pounds and euros refuse to mix.
	euros := money.New(1999, money.EUR)
	sum, err := price.Add(euros)
	fmt.Println("pounds + euros:", sum, "| err:", err)

	// A 100.00 bill for three people, and 19.99 shared 70/30.
	bill := money.New(10000, money.GBP)
	parts, _ := bill.Split(3)
	fmt.Print("split 3:")
	for _, p := range parts {
		fmt.Print(" ", p.Display())
	}
	fmt.Println()

	shares, _ := price.Allocate(70, 30)
	fmt.Print("allocate 70/30:")
	for _, s := range shares {
		fmt.Print(" ", s.Display())
	}
	fmt.Println()

	// New hands back a pointer, so == compares addresses.
	a := money.New(1999, money.GBP)
	b := money.New(1999, money.GBP)
	same, _ := a.Equals(b)
	fmt.Println("a == b:", a == b, "| a.Equals(b):", same)
}

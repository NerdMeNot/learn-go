// A misspelled currency code is accepted, and the mistake turns up somewhere else.
package main

import (
	"fmt"

	"github.com/Rhymond/go-money"
)

func main() {
	good := money.New(1999, money.GBP)
	typo := money.New(1999, "GPB")
	lower := money.New(1999, "gbp")

	fmt.Println("good: ", good.Display())
	fmt.Println("typo: ", typo.Display())
	fmt.Println("lower:", lower.Display(), "| code:", lower.Currency().Code)
	fmt.Println("GetCurrency(\"GPB\") is nil:", money.GetCurrency("GPB") == nil)

	sum, err := good.Add(typo)
	fmt.Println("good + typo:", sum == nil, "| err:", err)
}

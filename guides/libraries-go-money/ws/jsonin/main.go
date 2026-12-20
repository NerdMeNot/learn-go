// What money.Money writes as JSON, and what it makes of four different inputs.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/Rhymond/go-money"
)

func main() {
	out, _ := json.Marshal(money.New(1999, money.GBP))
	fmt.Println("marshal:", string(out))

	inputs := []string{
		`{"amount": 1999, "currency": "GBP"}`,
		`{"amount": 19.99, "currency": "GBP"}`,
		`{"amount": "19.99", "currency": "GBP"}`,
		`{"amount": 1999}`,
	}
	for _, in := range inputs {
		var m money.Money
		if err := json.Unmarshal([]byte(in), &m); err != nil {
			fmt.Printf("%-40s -> error: %v\n", in, err)
			continue
		}
		fmt.Printf("%-40s -> amount %d, code %q, shows %s\n", in, m.Amount(), m.Currency().Code, m.Display())
	}
}

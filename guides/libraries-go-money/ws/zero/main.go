// A Money you never filled in: fine to ask about, fine to encode, not fine to show.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/Rhymond/go-money"
)

type Order struct {
	ID    int
	Total money.Money
}

func main() {
	var o Order
	fmt.Println("IsZero:", o.Total.IsZero(), "| Amount:", o.Total.Amount())

	out, err := json.Marshal(o)
	fmt.Println("JSON:", string(out), "| err:", err)

	fmt.Println("Display:", o.Total.Display())
}

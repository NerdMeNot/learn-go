// What a price looks like on the wire, and what a client sends back.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/shopspring/decimal"
)

type Item struct {
	Name  string          `json:"name"`
	Price decimal.Decimal `json:"price"`
}

// Money writes two decimal places, as the library's README suggests.
type Money struct{ decimal.Decimal }

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(`"` + m.StringFixed(2) + `"`), nil
}

type Fixed struct {
	Name  string `json:"name"`
	Price Money  `json:"price"`
}

func main() {
	price := decimal.RequireFromString("2.50")

	out, _ := json.Marshal(Item{"coffee", price})
	fmt.Println("default:     ", string(out))

	out, _ = json.Marshal(Fixed{"coffee", Money{price}})
	fmt.Println("with Money:  ", string(out))

	for _, in := range []string{
		`{"name":"tea","price":"1.20"}`,
		`{"name":"tea","price":1.20}`,
	} {
		var item Item
		err := json.Unmarshal([]byte(in), &item)
		fmt.Printf("read %-30s -> %v (%v)\n", in, item.Price, err)
	}

	decimal.MarshalJSONWithoutQuotes = true
	out, _ = json.Marshal(Item{"coffee", price})
	fmt.Println("no quotes:   ", string(out))
}

// Decimals in JSON: what goes out, what comes in, and a wrapper that accepts both.
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cockroachdb/apd/v3"
)

type Item struct {
	Name  string      `json:"name"`
	Price apd.Decimal `json:"price"`
}

// Price accepts a JSON string or a JSON number.
type Price struct{ apd.Decimal }

func (p *Price) UnmarshalJSON(b []byte) error {
	_, _, err := p.SetString(strings.Trim(string(b), `"`))
	return err
}

type Quote struct {
	Price Price `json:"price"`
}

func main() {
	price, _, err := apd.NewFromString("2.50")
	if err != nil {
		panic(err)
	}
	item := Item{"coffee", *price}

	out, err := json.Marshal(item)
	fmt.Println("Marshal(item):  ", string(out), err)
	out, err = json.Marshal(&item)
	fmt.Println("Marshal(&item): ", string(out), err)

	var in Item
	err = json.Unmarshal([]byte(`{"name":"tea","price":"1.20"}`), &in)
	fmt.Println("string in:      ", in.Price.String(), err)
	err = json.Unmarshal([]byte(`{"name":"tea","price":1.20}`), &in)
	fmt.Println("number in:      ", in.Price.String(), err)

	var q Quote
	err = json.Unmarshal([]byte(`{"price":1.20}`), &q)
	fmt.Println("wrapper, number:", q.Price.String(), err)
	err = json.Unmarshal([]byte(`{"price":"1.20"}`), &q)
	fmt.Println("wrapper, string:", q.Price.String(), err)
}

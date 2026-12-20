// A struct with fields swag has to guess about. Each one is printed as it
// goes over the wire, and as the generated docs describe it.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "example.com/notes/bite1/docs"
	"github.com/shopspring/decimal"
	"github.com/swaggo/swag"
)

// Order is something somebody bought.
type Order struct {
	Price decimal.Decimal `json:"price"`
	Blob  []byte          `json:"blob"`
	Note  sql.NullString  `json:"note"`
}

// main holds the general API info for swag.
//
//	@title		Shop API
//	@version	1.0
func main() {
	order := Order{
		Price: decimal.RequireFromString("19.99"),
		Blob:  []byte("hi"),
		Note:  sql.NullString{String: "gift", Valid: true},
	}
	wire, _ := json.Marshal(order)
	var onWire map[string]json.RawMessage
	json.Unmarshal(wire, &onWire)

	doc, err := swag.ReadDoc()
	if err != nil {
		panic(err)
	}
	var spec struct {
		Definitions map[string]struct {
			Properties map[string]json.RawMessage
		}
	}
	if err := json.Unmarshal([]byte(doc), &spec); err != nil {
		panic(err)
	}
	for _, field := range []string{"price", "blob", "note"} {
		var shape map[string]any
		json.Unmarshal(spec.Definitions["main.Order"].Properties[field], &shape)
		out, _ := json.Marshal(shape)
		fmt.Printf("%-5s wire %-22s docs %s\n", field, onWire[field], out)
	}
}

// getOrder returns one order.
//
//	@Success	200	{object}	Order
//	@Router		/orders/1 [get]
func getOrder() {}

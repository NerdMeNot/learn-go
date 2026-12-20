// The same struct, with swaggertype tags on the fields swag got wrong.
package main

import (
	"encoding/json"
	"fmt"

	_ "example.com/notes/bite1fix/docs"
	"github.com/shopspring/decimal"
	"github.com/swaggo/swag"
)

// Order is something somebody bought.
type Order struct {
	Price decimal.Decimal `json:"price" swaggertype:"string"`
	Blob  []byte          `json:"blob" swaggertype:"string" format:"byte"`
}

// main holds the general API info for swag.
//
//	@title		Shop API
//	@version	1.0
func main() {
	order := Order{
		Price: decimal.RequireFromString("19.99"),
		Blob:  []byte("hi"),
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
	for _, field := range []string{"price", "blob"} {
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

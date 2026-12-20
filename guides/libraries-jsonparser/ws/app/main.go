// Command app pulls a few values out of an order webhook without declaring a struct.
package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/buger/jsonparser"
)

var body = []byte(`{
  "event": "order.paid",
  "order": {
    "id": "A7",
    "customer": {"email": "ada@example.com"},
    "items": [
      {"sku": "tea", "qty": 2, "price": 450},
      {"sku": "kettle", "qty": 1, "price": 3900}
    ]
  }
}`)

func main() {
	// A path is one string per step, not one dotted string.
	email, err := jsonparser.GetString(body, "order", "customer", "email")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("email: ", email)

	total := int64(0)
	_, err = jsonparser.ArrayEach(body, func(item []byte, _ jsonparser.ValueType, _ int, _ error) {
		qty, qtyErr := jsonparser.GetInt(item, "qty")
		price, priceErr := jsonparser.GetInt(item, "price")
		if err := errors.Join(qtyErr, priceErr); err != nil {
			log.Fatal(err)
		}
		total += qty * price
	}, "order", "items")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("total: ", total)

	_, err = jsonparser.GetString(body, "order", "coupon")
	fmt.Println("coupon:", err)
	fmt.Println("missing:", errors.Is(err, jsonparser.KeyPathNotFoundError))
}

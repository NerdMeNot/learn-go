// Command app pulls a few values out of an order webhook without declaring a struct.
package main

import (
	"fmt"

	"github.com/tidwall/gjson"
)

const body = `{
  "event": "order.paid",
  "order": {
    "id": "A7",
    "customer": {"email": "ada@example.com"},
    "items": [
      {"sku": "tea", "qty": 2, "price": 450},
      {"sku": "kettle", "qty": 1, "price": 3900}
    ]
  }
}`

func main() {
	// Get never complains about broken JSON, so ask first.
	if !gjson.Valid(body) {
		fmt.Println("not JSON")
		return
	}

	fmt.Println("event: ", gjson.Get(body, "event"))
	fmt.Println("email: ", gjson.Get(body, "order.customer.email"))
	fmt.Println("skus:  ", gjson.Get(body, "order.items.#.sku"))
	fmt.Println("pricey:", gjson.Get(body, "order.items.#(price>1000).sku"))

	coupon := gjson.Get(body, "order.coupon")
	fmt.Printf("coupon: %q, exists: %t\n", coupon.String(), coupon.Exists())
}

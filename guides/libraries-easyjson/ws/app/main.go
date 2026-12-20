package main

import (
	"fmt"
	"log"

	"github.com/mailru/easyjson"

	"shop/shop"
)

func main() {
	in := []byte(`{"id":41,"email":"ada@example.com","items":["tea","mug"]}`)

	var order shop.Order
	if err := easyjson.Unmarshal(in, &order); err != nil {
		log.Fatal(err)
	}
	fmt.Println("order", order.ID, "has", len(order.Items), "items")

	order.Items = append(order.Items, "spoon")
	out, err := easyjson.Marshal(&order)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(out))

	// An id that arrives as a string is still an error.
	err = easyjson.Unmarshal([]byte(`{"id":"41"}`), &order)
	fmt.Println(err)
}

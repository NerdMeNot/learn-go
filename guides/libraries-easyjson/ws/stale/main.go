package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/mailru/easyjson"

	"shop/shop"
)

func main() {
	in := []byte(`{"id":41,"note":"leave it next door"}`)

	var order shop.Order
	if err := easyjson.Unmarshal(in, &order); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("decoded: %+v\n", order)

	// Plain encoding/json, to show it isn't only easyjson's own functions.
	out, err := json.Marshal(order)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("encoded:", string(out))
}

package main

import (
	"encoding/json"
	"fmt"

	"github.com/mailru/easyjson"

	"shop/shop"
)

// plain has the same fields as shop.Order and none of the generated methods.
type plain shop.Order

func main() {
	in := []byte(`{"ID":41,"Email":"ada@example.com"}`)

	var before plain
	err := json.Unmarshal(in, &before)
	fmt.Printf("encoding/json, no generated code: id=%d email=%q err=%v\n", before.ID, before.Email, err)

	var direct shop.Order
	err = easyjson.Unmarshal(in, &direct)
	fmt.Printf("easyjson.Unmarshal:               id=%d email=%q err=%v\n", direct.ID, direct.Email, err)

	var after shop.Order
	err = json.Unmarshal(in, &after)
	fmt.Printf("encoding/json, generated code:    id=%d email=%q err=%v\n", after.ID, after.Email, err)
}

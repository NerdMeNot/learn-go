package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func main() {
	body := []byte(`{"id": 9007199254740993, "qty": 3}`)

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("qty: %T %v\n", data["qty"], data["qty"])
	fmt.Printf("id:  %.0f (the JSON said 9007199254740993)\n", data["id"])

	// UseNumber keeps each number as its text, in a json.Number.
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var exact map[string]any
	if err := dec.Decode(&exact); err != nil {
		fmt.Println(err)
		return
	}
	id, err := exact["id"].(json.Number).Int64()
	fmt.Printf("id with UseNumber: %d %v\n", id, err)

	// Best of all: a struct field with the type you want.
	var typed struct {
		ID  int64 `json:"id"`
		Qty int   `json:"qty"`
	}
	err = json.Unmarshal(body, &typed)
	fmt.Printf("struct: %+v %v\n", typed, err)
}

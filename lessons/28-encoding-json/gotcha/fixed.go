package main

import (
	"encoding/json"
	"fmt"
)

type Product struct {
	Name  string `json:"name"`
	Stock *int   `json:"stock,omitempty"` // nil: unknown, left out; 0: sold out, kept
}

func main() {
	soldOut, twelve := 0, 12
	products := []Product{
		{Name: "mug", Stock: &soldOut},
		{Name: "pen", Stock: &twelve},
	}
	out, err := json.Marshal(products)
	if err != nil {
		fmt.Println("cannot encode:", err)
		return
	}
	fmt.Println(string(out))
}

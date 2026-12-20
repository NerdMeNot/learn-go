package main

import (
	"encoding/json"
	"fmt"
)

type Product struct {
	Name  string `json:"name"`
	Stock int    `json:"stock,omitempty"` // leave it out when we don't know it
}

func main() {
	products := []Product{
		{Name: "mug", Stock: 0}, // sold out
		{Name: "pen", Stock: 12},
	}
	out, err := json.Marshal(products)
	if err != nil {
		fmt.Println("cannot encode:", err)
		return
	}
	fmt.Println(string(out))
}

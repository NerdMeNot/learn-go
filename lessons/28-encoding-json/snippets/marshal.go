package main

import (
	"encoding/json"
	"fmt"
)

type Order struct {
	ID    int               `json:"id"`
	Items []string          `json:"items"`
	Notes []string          `json:"notes"`
	Meta  map[string]string `json:"meta"`
	Raw   []byte            `json:"raw"`
	Price float64           `json:"price"`
	Text  string            `json:"text"`
}

func main() {
	o := Order{
		ID:    7,
		Items: []string{"mug"},
		Notes: nil, // a nil slice
		Meta:  map[string]string{"zone": "eu", "channel": "web"},
		Raw:   []byte("hi"),
		Price: 10.0,
		Text:  "<b>&</b>",
	}
	out, err := json.Marshal(o)
	if err != nil {
		fmt.Println("cannot encode:", err)
		return
	}
	fmt.Println(string(out))

	pretty, _ := json.MarshalIndent(map[string]int{"b": 2, "a": 1}, "", "  ")
	fmt.Println(string(pretty))
}

package main

import (
	"encoding/json"
	"fmt"
)

type Contact struct {
	Name  string `json:"name"`
	phone string `json:"phone"`
}

func main() {
	text, _ := json.Marshal(Contact{Name: "Ana", phone: "555-0101"})
	fmt.Println(string(text))
}

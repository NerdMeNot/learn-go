package main

import (
	"encoding/json"
	"fmt"
)

type Contact struct {
	Name  string
	phone string // lower case: hidden from other packages
}

func main() {
	text, _ := json.Marshal(Contact{Name: "Ana", phone: "555-0101"})
	fmt.Println(string(text))
}

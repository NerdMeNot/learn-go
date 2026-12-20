package main

import (
	"encoding/json"
	"fmt"
)

type Contact struct {
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"` // left out when empty
}

func main() {
	a, _ := json.Marshal(Contact{Name: "Ana", Phone: "555-0101"})
	b, _ := json.Marshal(Contact{Name: "Bo"})
	fmt.Println(string(a))
	fmt.Println(string(b))
}

package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	body := []byte(`{"name": "Ana", "age": 30}`)

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Println("bad JSON:", err)
		return
	}

	// encoding/json decodes every JSON number into an any as float64.
	// The comma-ok form reports a wrong type instead of panicking.
	name, ok1 := data["name"].(string)
	age, ok2 := data["age"].(float64)
	if !ok1 || !ok2 {
		fmt.Printf("unexpected types: name %T, age %T\n", data["name"], data["age"])
		return
	}
	fmt.Println(name, "next year:", int(age)+1)
}

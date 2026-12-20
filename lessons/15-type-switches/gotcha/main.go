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

	name := data["name"].(string)
	age := data["age"].(int)
	fmt.Println(name, "next year:", age+1)
}

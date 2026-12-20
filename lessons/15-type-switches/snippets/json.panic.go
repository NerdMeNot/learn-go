package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	text := []byte(`{"name": "shop", "port": 8080}`)

	var settings map[string]any
	if err := json.Unmarshal(text, &settings); err != nil {
		fmt.Println(err)
		return
	}
	port := settings["port"].(int)
	fmt.Println("next port:", port+1)
}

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
	port, ok := settings["port"].(float64)
	if !ok {
		fmt.Printf("port is a %T, not a number\n", settings["port"])
		return
	}
	fmt.Println("next port:", int(port)+1)
}

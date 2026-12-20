package main

import "fmt"

func main() {
	settings := map[string]any{"name": "shop", "port": "8080"}

	port, ok := settings["port"].(int)
	fmt.Println("int?", port, ok)

	text, ok := settings["port"].(string)
	fmt.Printf("string? %q %v\n", text, ok)
}

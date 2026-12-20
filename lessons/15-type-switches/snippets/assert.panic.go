package main

import "fmt"

func main() {
	settings := map[string]any{"name": "shop", "port": "8080"}

	port := settings["port"].(int)
	fmt.Println("next port:", port+1)
}

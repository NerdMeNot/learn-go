package main

import "fmt"

func main() {
	settings := map[string]any{"name": "shop", "port": 8080}

	port := settings["port"]
	fmt.Println(port + 1)
}

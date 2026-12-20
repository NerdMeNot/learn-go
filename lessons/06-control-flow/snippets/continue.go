package main

import "fmt"

func main() {
	commands := []string{"add", "", "save"}
	for _, cmd := range commands {
		if cmd == "" {
			continue
		}
		fmt.Println("running", cmd)
	}
}

package main

import "fmt"

func main() {
	commands := []string{"add", "save", "quit"}
	for cmd := range commands {
		fmt.Println(cmd)
	}
}

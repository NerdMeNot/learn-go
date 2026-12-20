package main

import "fmt"

func main() {
	commands := []string{"add", "save", "quit"}
	for i, cmd := range commands {
		fmt.Println(i, cmd)
	}
}

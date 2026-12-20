package main

import "fmt"

func main() {
	commands := []string{"add", "add", "quit", "add"}
	added := 0
	for _, cmd := range commands {
		switch cmd {
		case "add":
			added++
		case "quit":
			fmt.Println("quitting")
			break // stop reading commands
		}
	}
	fmt.Println("added:", added)
}

package main

import "fmt"

func main() {
	commands := []string{"add", "add", "quit", "add"}
	added := 0
loop:
	for _, cmd := range commands {
		switch cmd {
		case "add":
			added++
		case "quit":
			fmt.Println("quitting")
			break loop // the label names the loop, not the switch
		}
	}
	fmt.Println("added:", added)
}

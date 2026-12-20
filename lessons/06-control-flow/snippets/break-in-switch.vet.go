package main

import "fmt"

func main() {
	for _, cmd := range []string{"add", "quit", "add"} {
		switch cmd {
		case "add":
			fmt.Println("adding")
		case "quit":
			fmt.Println("quitting")
			break // stop the loop here
		}
	}
}

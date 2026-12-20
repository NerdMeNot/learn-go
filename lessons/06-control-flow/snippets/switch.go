package main

import "fmt"

func main() {
	for _, cmd := range []string{"add", "q", "dance"} {
		switch cmd {
		case "add":
			fmt.Println("adding")
		case "quit", "q":
			fmt.Println("quitting")
		default:
			fmt.Println("no idea what this is:", cmd)
		}
	}
}

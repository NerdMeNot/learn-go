package main

import "fmt"

func greet(name string) string {
	if name == "" {
		return "Hello, stranger"
	}
	return "Hello, " + name
}

func main() {
	names := []string{"Ada", "", "Linus"}
	for _, name := range names {
		fmt.Println(greet(name))
	}
}

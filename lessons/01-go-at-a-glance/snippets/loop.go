package main

import "fmt"

func greet(name string) string {
	return "Hello, " + name
}

func main() {
	names := []string{"Ada", "Grace", "Linus"}
	for _, name := range names {
		fmt.Println(greet(name))
	}
}

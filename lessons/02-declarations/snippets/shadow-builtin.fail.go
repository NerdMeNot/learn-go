package main

import "fmt"

func main() {
	names := []string{"ana", "bo"}
	len := len(names)
	fmt.Println("count:", len)
	fmt.Println("first name length:", len(names[0]))
}

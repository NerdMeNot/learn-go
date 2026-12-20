package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

func main() {
	var c *Contact // points at nothing yet
	fmt.Println("c == nil:", c == nil)
	fmt.Println("name:", c.Name)
}

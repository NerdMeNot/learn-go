package main

import "fmt"

type Contact struct {
	Name string
}

func main() {
	a := &Contact{"Ana"}
	b := &Contact{"Ana"}
	fmt.Println("a == b:", a == b)     // two different structs
	fmt.Println("*a == *b:", *a == *b) // the same field values
}

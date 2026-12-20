package main

import "fmt"

type Contact struct {
	Name  string
	Phone string
	Age   int
}

func main() {
	b := Contact{Name: "Bo"}
	var c Contact

	fmt.Printf("b: %+v\n", b)
	fmt.Printf("c: %+v\n", c)
}

package main

import "fmt"

type Contact struct {
	Name string
	Age  int
}

func main() {
	n := new(int) // a new int, set to 0; n is its address
	*n = 5
	fmt.Println("*n:", *n)

	c := &Contact{Name: "Ana"} // a pointer to a new struct
	fmt.Printf("c: %+v\n", *c)

	age := new(30) // since Go 1.26: new with a value
	fmt.Println("*age:", *age)
}

package main

import "fmt"

func main() {
	age := 30
	p := &age // p holds the address of age

	fmt.Println("*p:", *p) // read through p

	*p = 31 // write through p
	fmt.Println("age:", age)
	fmt.Printf("p has type %T\n", p)
}

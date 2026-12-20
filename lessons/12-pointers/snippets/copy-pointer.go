package main

import "fmt"

func main() {
	age := 30
	p := &age
	q := p // copies the address

	*q = 40
	fmt.Println("age:", age, " *p:", *p)
	fmt.Println("p == q:", p == q)
}

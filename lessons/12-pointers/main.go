package main

import "fmt"

func double(n *int) {
	*n *= 2 // change the int that n points at
}

func main() {
	x := 21
	p := &x // p holds the address of x

	fmt.Println("x:", x, " *p:", *p)
	*p = 22
	fmt.Println("x after *p = 22:", x)

	double(&x)
	fmt.Println("x after double(&x):", x)

	var none *int
	fmt.Println("none == nil:", none == nil)
}

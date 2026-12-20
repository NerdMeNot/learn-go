package main

import "fmt"

func main() {
	price := 2.50
	fmt.Println("three cups:", price*3)

	var discount float64 = 1
	fmt.Printf("discount: %v, a %T\n", discount, discount)
}

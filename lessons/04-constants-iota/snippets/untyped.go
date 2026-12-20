package main

import "fmt"

const limit = 5 // untyped: takes the type its use needs

func main() {
	var n int = limit
	var f float64 = limit
	var b byte = limit
	fmt.Println("n:", n, "f:", f, "b:", b)
	fmt.Printf("as needed: %T %T %T\n", n, f, b)
	fmt.Printf("on its own: %T\n", limit) // with no type asked for, the default: int
}

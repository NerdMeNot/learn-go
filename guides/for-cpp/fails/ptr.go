package main

import "fmt"

// Pointer arithmetic, as C++ writes it to walk an array.
func main() {
	a := [3]int{10, 20, 30}
	p := &a[0]
	p++
	fmt.Println(*p)
}

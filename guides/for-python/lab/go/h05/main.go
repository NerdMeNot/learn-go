package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	b := a[:2] // a window onto a's array, not a copy
	b = append(b, 99)
	fmt.Println(a, b)
}

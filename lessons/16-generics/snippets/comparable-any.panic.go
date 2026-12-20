package main

import "fmt"

func Same[T comparable](a, b T) bool {
	return a == b
}

func main() {
	fmt.Println(Same("go", "go"))

	var a, b any = []int{1}, []int{1} // two slices, each inside an any
	fmt.Println(Same(a, b))
}

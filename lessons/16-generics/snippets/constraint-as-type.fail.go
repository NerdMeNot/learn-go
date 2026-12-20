package main

import "fmt"

type Number interface {
	~int | ~float64
}

func main() {
	var n Number = 3 // a constraint with a type list is not a type you can store
	fmt.Println(n)
}

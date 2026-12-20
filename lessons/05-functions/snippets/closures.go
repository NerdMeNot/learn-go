package main

import "fmt"

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	a := counter()
	b := counter()
	fmt.Println("a:", a(), a(), a())
	fmt.Println("b:", b())
}

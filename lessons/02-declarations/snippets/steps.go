package main

import "fmt"

func main() {
	a, b := 0, 1
	for n := 1; n <= 5; n++ {
		a, b = b, a+b
		fmt.Println("after step", n, "a is", a, "and b is", b)
	}
}

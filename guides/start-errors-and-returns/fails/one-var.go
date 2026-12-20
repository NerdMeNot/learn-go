// Doesn't compile: Atoi gives two results, and each must have a place to go.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := strconv.Atoi("42")
	fmt.Println(n)

	a, b, c := strconv.Atoi("42")
	fmt.Println(a, b, c)

	next := strconv.Atoi("42") + 1
	fmt.Println(next)
}

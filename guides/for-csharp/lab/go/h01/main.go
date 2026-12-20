package main

import (
	"fmt"
	"strconv"
)

// The same habit in Go: there is nothing to catch. Atoi returns the error as a
// second result, and `_` throws it away.
func main() {
	n, _ := strconv.Atoi("abc")
	fmt.Println("n =", n)
}

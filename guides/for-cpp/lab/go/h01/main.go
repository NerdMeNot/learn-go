package main

import (
	"fmt"
	"strconv"
)

// The same habit in Go: there is nothing to catch. Atoi returns the error as a
// second result, and `_` throws it away.
func parse(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func main() {
	n := parse("abc")
	fmt.Println("n =", n)
}

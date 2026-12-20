package main

import (
	"fmt"
	"strconv"
)

// The Go way: the error is a value, checked where the call is.
func main() {
	n, err := strconv.Atoi("abc")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("n =", n)
}

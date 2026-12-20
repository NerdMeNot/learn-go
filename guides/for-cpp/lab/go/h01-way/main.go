package main

import (
	"fmt"
	"strconv"
)

// The Go way: the error is a value. parse hands it back with context, and the
// caller decides, right at the call.
func parse(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", s, err)
	}
	return n, nil
}

func main() {
	n, err := parse("abc")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("n =", n)
}

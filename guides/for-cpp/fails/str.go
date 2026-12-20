package main

import "fmt"

// A Go string is an immutable sequence of bytes: s[0] can be read, not set.
func main() {
	s := "hello"
	s[0] = 'H'
	fmt.Println(s)
}

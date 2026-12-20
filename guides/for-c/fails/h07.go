package main

import "fmt"

func main() {
	s := "hello"
	s[0] = 'H' // a Go string cannot be changed
	fmt.Println(s)
}

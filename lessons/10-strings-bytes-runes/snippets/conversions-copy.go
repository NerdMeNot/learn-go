package main

import "fmt"

func main() {
	s := "hello"
	b := []byte(s) // a copy of the bytes, which can be changed
	b[0] = 'J'
	fmt.Println("s:", s, "b:", string(b))

	r := []rune("héllo") // decoded into characters
	r[1] = 'a'
	fmt.Println("r:", string(r))

	s2 := s[1:3] // a substring shares memory with s; strings never change, so that is safe
	fmt.Println("s2:", s2)
}

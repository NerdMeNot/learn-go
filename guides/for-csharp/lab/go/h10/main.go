package main

import "fmt"

// A Go string is a read-only slice of bytes, usually UTF-8. len counts bytes, and
// s[1] is a byte. é is two bytes in UTF-8.
func main() {
	s := "héllo"
	fmt.Println(len(s))
	fmt.Println(s[1])
	fmt.Printf("%q\n", s[:2])
}

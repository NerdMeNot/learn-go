package main

import (
	"fmt"
	"strings"
)

func main() {
	// Copy the bytes out, change them, make a new string.
	b := []byte("hello")
	b[0] = 'H'
	s := string(b)
	fmt.Println(s, "len", len(s))

	// len counts bytes, as strlen does; there is no terminating NUL.
	t := "héllo"
	fmt.Println(t, "len", len(t), "runes", len([]rune(t)))

	// To build a string piece by piece, use a strings.Builder.
	var sb strings.Builder
	for i := range 3 {
		fmt.Fprintf(&sb, "%d;", i)
	}
	fmt.Println(sb.String())
}

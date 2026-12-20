package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo"
	fmt.Println(utf8.RuneCountInString(s), "characters,", len(s), "bytes")

	r := []rune(s) // decode to code points to index by character
	fmt.Println(string(r[1]), string(r[:2]))

	for i, c := range s { // range over a string decodes it
		fmt.Print(i, ":", string(c), " ")
	}
	fmt.Println()
}

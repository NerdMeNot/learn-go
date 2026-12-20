package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "a\xffb" // a byte that cannot start a UTF-8 character
	fmt.Println("len:", len(s), "valid:", utf8.ValidString(s))
	for i, r := range s {
		fmt.Printf("at %d: %q (%U)\n", i, r, r)
	}
	fmt.Printf("as %%q: %q\n", s)

	cut := "é"[:1] // half of a two-byte character
	fmt.Printf("cut: %q valid: %v\n", cut, utf8.ValidString(cut))
}

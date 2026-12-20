package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	for _, name := range []string{"Ana", "Élodie", ""} {
		r, size := utf8.DecodeRuneInString(name)
		fmt.Printf("%q: rune %q, %d bytes\n", name, r, size)
	}
}

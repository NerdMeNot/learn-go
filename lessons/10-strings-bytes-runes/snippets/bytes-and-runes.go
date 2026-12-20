package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	name := "José"
	fmt.Println("bytes:", len(name))
	fmt.Println("runes:", utf8.RuneCountInString(name))
	fmt.Printf("each byte: % x\n", name)
	fmt.Printf("each rune: %q\n", []rune(name))
}

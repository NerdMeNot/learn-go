package main

import (
	"fmt"
	"unicode/utf8"
)

// The Go way: count and walk runes (Unicode code points) when the text matters.
func main() {
	s := "héllo"
	fmt.Println(utf8.RuneCountInString(s))
	for i, r := range s {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()
	fmt.Println(string([]rune(s)[:2]))
}

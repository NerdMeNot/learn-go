// The Go way: count and index runes when you mean characters.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo"
	fmt.Println(utf8.RuneCountInString(s))
	r := []rune(s)
	fmt.Println(string(r[1]))
	fmt.Println(string(r[:2]))
	fmt.Println(utf8.RuneCountInString("😀"))
	for i, c := range s {
		fmt.Print(i, ":", string(c), " ")
	}
	fmt.Println()
}

package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println("bytes:", len(s))
	fmt.Println("characters:", utf8.RuneCountInString(s))
	fmt.Println("upper:", strings.ToUpper(s))
	fmt.Println("has 世界:", strings.Contains(s, "世界"))

	for i, r := range "hé世" { // i is a byte offset, r a character
		fmt.Printf("at %d: %c\n", i, r)
	}

	var b strings.Builder
	for i := range 3 {
		fmt.Fprintf(&b, "%d;", i)
	}
	fmt.Println("built:", b.String())
}

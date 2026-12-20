package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
)

func main() {
	text := "first line\nsecond line\nno newline at the end"
	for line := range strings.Lines(text) {
		fmt.Printf("%q\n", line) // each line keeps its "\n"
	}

	for part := range strings.SplitSeq("a,b,,c", ",") {
		fmt.Printf("[%s]", part)
	}
	fmt.Println()

	for word := range strings.FieldsSeq("  spaced   out\twords ") {
		fmt.Printf("[%s]", word)
	}
	fmt.Println()

	for word := range strings.FieldsFuncSeq("go1.27,iter;seq", func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		fmt.Printf("[%s]", word)
	}
	fmt.Println()

	for line := range bytes.Lines([]byte("raw\nbytes\n")) {
		fmt.Printf("%q ", line)
	}
	fmt.Println()
}

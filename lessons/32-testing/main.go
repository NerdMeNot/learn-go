package main

import (
	"fmt"
	"strings"
	"unicode"
)

// Slug turns a title into a piece of a URL: "Hello, World!" becomes "hello-world".
func Slug(title string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(title) {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			gap = true
			continue
		}
		if gap && b.Len() > 0 {
			b.WriteByte('-')
		}
		b.WriteRune(r)
		gap = false
	}
	return b.String()
}

func main() {
	fmt.Println(Slug("Hello, World!"))
}

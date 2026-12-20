// The README says an alphabet can be up to 255 characters. The code checks bytes.
package main

import (
	"fmt"
	"strings"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

// alphabet returns n distinct characters starting at the given code point.
func alphabet(start rune, n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteRune(start + rune(i))
	}
	return b.String()
}

func try(label, alpha string) {
	id, err := gonanoid.Generate(alpha, 6)
	fmt.Printf("%-28s %3d characters, %3d bytes: %q, %v\n", label, len([]rune(alpha)), len(alpha), id, err)
}

func main() {
	try("ASCII letters", alphabet('A', 26))
	try("63 emoji", alphabet(0x1F600, 63))
	try("64 emoji", alphabet(0x1F600, 64))
	try("127 Cyrillic letters", alphabet(0x0400, 127))
	try("128 Cyrillic letters", alphabet(0x0400, 128))
}

// Package tokenize splits text into lower-case words. It is internal: only
// code inside example.com/wordcount can import it.
package tokenize

import (
	"strings"
	"unicode"
)

// Words returns the words of text in lower case, split at anything that is
// not a letter.
func Words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
}

package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Initials returns the first letter of each word in name, upper-cased:
// "ada lovelace" gives "AL", and "élodie žák" gives "ÉŽ". Words are separated
// by spaces (strings.Fields). An empty name gives "".
func Initials(name string) string {
	var b strings.Builder
	for _, word := range strings.Fields(name) {
		r, _ := utf8.DecodeRuneInString(word)
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

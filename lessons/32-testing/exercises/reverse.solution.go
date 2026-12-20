package text

import (
	"errors"
	"unicode/utf8"
)

// Reverse returns s with its characters (runes) in the opposite order. Text that
// is not valid UTF-8 cannot be reversed by character, so it is an error.
func Reverse(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", errors.New("input is not valid UTF-8")
	}
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r), nil
}

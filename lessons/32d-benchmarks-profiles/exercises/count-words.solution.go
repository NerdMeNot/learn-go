package words

import "unicode"

// CountWords counts the words of s: runs of characters that are not spaces, where a space
// is anything unicode.IsSpace says is one. It must not allocate.
func CountWords(s string) int {
	n, inWord := 0, false
	for _, r := range s {
		space := unicode.IsSpace(r)
		if !space && !inWord {
			n++
		}
		inWord = !space
	}
	return n
}

package words

import "strings"

// Count returns how many times each word appears in text. Words are separated
// by spaces or newlines (strings.Fields splits on them), and case does not
// matter: "Go go GO" is three of "go". An empty text gives an empty map.
func Count(text string) map[string]int {
	counts := map[string]int{}
	for _, word := range strings.Fields(text) {
		counts[strings.ToLower(word)]++
	}
	return counts
}

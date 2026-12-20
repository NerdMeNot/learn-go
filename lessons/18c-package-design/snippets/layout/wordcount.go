// Package wordcount counts the words in a text.
package wordcount

import "example.com/wordcount/internal/tokenize"

// Count returns how many times each word appears in text, ignoring case.
func Count(text string) map[string]int {
	counts := map[string]int{}
	for _, w := range tokenize.Words(text) {
		counts[w]++
	}
	return counts
}

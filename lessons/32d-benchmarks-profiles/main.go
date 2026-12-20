package main

import (
	"fmt"
	"strings"
)

// CountFields counts the words of s by splitting it: simple, but it builds a slice.
func CountFields(s string) int {
	return len(strings.Fields(s))
}

// CountWords counts the words of s in one pass, without building anything.
func CountWords(s string) int {
	n, inWord := 0, false
	for _, r := range s {
		space := r == ' ' || r == '\n' || r == '\t'
		if !space && !inWord {
			n++
		}
		inWord = !space
	}
	return n
}

func main() {
	fmt.Println(CountFields("the quick brown fox"), CountWords("the quick brown fox"))
}

package main

import (
	"fmt"
	"unicode/utf8"

	"github.com/sahilm/fuzzy"
)

func main() {
	// Both have 8 characters. Which one should win for "ab"?
	data := []string{"azzzzzzb", "ab漢字漢字漢字"}
	for _, m := range fuzzy.Find("ab", data) {
		fmt.Printf("%s: %d characters, %2d bytes, score %2d\n",
			m.Str, utf8.RuneCountInString(m.Str), len(m.Str), m.Score)
	}
}

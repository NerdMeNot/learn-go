package main

import (
	"fmt"
	"strings"

	"github.com/sahilm/fuzzy"
)

func main() {
	files := []string{"cmd/main.go", "docs/main go notes.txt", "internal/go/main_test.go"}
	for _, m := range fuzzy.Find("main go", files) {
		fmt.Printf("one pattern:  %q\n", m.Str)
	}
	fmt.Println()
	for _, s := range matchAll("main go", files) {
		fmt.Printf("each word:    %q\n", s)
	}
}

// matchAll keeps the strings that match every space-separated word.
func matchAll(query string, data []string) []string {
	for _, word := range strings.Fields(query) {
		var next []string
		for _, m := range fuzzy.Find(word, data) {
			next = append(next, m.Str)
		}
		data = next
	}
	return data
}

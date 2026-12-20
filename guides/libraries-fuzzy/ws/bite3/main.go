package main

import (
	"fmt"

	"github.com/sahilm/fuzzy"
)

func main() {
	files := []string{"main.go", "README.md", "Makefile"}

	// A search box that has just been opened.
	fmt.Println("empty pattern:", len(fuzzy.Find("", files)), "matches out of", len(files))

	// The fix is yours to write: an empty box shows everything.
	fmt.Println("after the fix:", len(results("", files)), "of", len(files))
	fmt.Println("typing 'm':   ", len(results("m", files)), "of", len(files))
}

func results(pattern string, data []string) fuzzy.Matches {
	if pattern == "" {
		all := make(fuzzy.Matches, len(data))
		for i, s := range data {
			all[i] = fuzzy.Match{Str: s, Index: i}
		}
		return all
	}
	return fuzzy.Find(pattern, data)
}

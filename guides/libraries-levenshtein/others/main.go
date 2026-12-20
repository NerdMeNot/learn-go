// The same typed words, asked of sahilm/fuzzy (a subsequence matcher) and of levenshtein.
package main

import (
	"fmt"

	"github.com/agnivade/levenshtein"
	"github.com/sahilm/fuzzy"
)

func main() {
	commands := []string{"commit", "checkout", "status", "branch", "rebase"}

	for _, typed := range []string{"cmt", "stauts"} {
		fmt.Printf("typed %q\n", typed)

		var found []string
		for _, m := range fuzzy.Find(typed, commands) {
			found = append(found, m.Str)
		}
		fmt.Println("  fuzzy.Find:      ", found)

		var near []string
		for _, c := range commands {
			if levenshtein.ComputeDistance(typed, c) <= 2 {
				near = append(near, c)
			}
		}
		fmt.Println("  distance <= 2:   ", near)
	}
}

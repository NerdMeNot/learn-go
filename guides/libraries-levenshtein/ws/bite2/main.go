// "Close enough" with a fixed cut-off, and with a cut-off that grows with the word.
package main

import (
	"fmt"

	"github.com/agnivade/levenshtein"
)

// suggest returns every candidate within maxDist(candidate) of typed.
func suggest(typed string, candidates []string, maxDist func(string) int) []string {
	var out []string
	for _, c := range candidates {
		if levenshtein.ComputeDistance(typed, c) <= maxDist(c) {
			out = append(out, c)
		}
	}
	return out
}

func main() {
	short := []string{"rm", "ls", "cd", "mv", "cp"}
	long := []string{"authentication", "authorization", "authenticator"}

	fixed := func(string) int { return 2 }
	scaled := func(c string) int { return max(1, len([]rune(c))/4) }

	fmt.Println("typed \"rn\"")
	fmt.Println("  cut-off of 2:       ", suggest("rn", short, fixed))
	fmt.Println("  a quarter of a word:", suggest("rn", short, scaled))
	fmt.Println("typed \"authentcaiton\"")
	fmt.Println("  cut-off of 2:       ", suggest("authentcaiton", long, fixed))
	fmt.Println("  a quarter of a word:", suggest("authentcaiton", long, scaled))
	fmt.Println()

	fmt.Println("authentcaiton to authentication:", levenshtein.ComputeDistance("authentcaiton", "authentication"))
	fmt.Println("Status to status:", levenshtein.ComputeDistance("Status", "status"))
}

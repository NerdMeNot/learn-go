// A "did you mean" for a tiny command line: the typed word, the distance to each
// command, and the closest one.
package main

import (
	"fmt"

	"github.com/agnivade/levenshtein"
)

func main() {
	fmt.Println("kitten to sitting:", levenshtein.ComputeDistance("kitten", "sitting"))
	fmt.Println("héllo to hello:   ", levenshtein.ComputeDistance("héllo", "hello"))
	fmt.Println("teh to the:       ", levenshtein.ComputeDistance("teh", "the"))
	fmt.Println()

	commands := []string{"commit", "checkout", "status", "branch", "rebase"}
	for _, typed := range []string{"comit", "stauts", "rebsae", "banch"} {
		best, bestDist := "", -1
		for _, c := range commands {
			d := levenshtein.ComputeDistance(typed, c)
			if bestDist == -1 || d < bestDist {
				best, bestDist = c, d
			}
		}
		fmt.Printf("%-7s did you mean %-8s (distance %d)\n", typed, best+"?", bestDist)
	}
}

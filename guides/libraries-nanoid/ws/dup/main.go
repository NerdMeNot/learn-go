// A letter that appears twice in an alphabet comes out twice as often.
package main

import (
	"fmt"
	"sort"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

func main() {
	// A hex alphabet, with "a" typed twice by mistake.
	const alphabet = "0123456789abcdefa"
	counts := map[rune]int{}
	const n = 100000
	id := gonanoid.MustGenerate(alphabet, n)
	for _, r := range id {
		counts[r]++
	}

	var letters []rune
	for r := range counts {
		letters = append(letters, r)
	}
	sort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })
	for _, r := range letters {
		fmt.Printf("%c %5d\n", r, counts[r])
	}
	// 17 characters in the alphabet: one share each, and "a" holds two of them.
	fmt.Printf("\n%d draws over %d characters: one share is about %d, so \"a\" should get about %d\n",
		n, len(alphabet), n/len(alphabet), 2*n/len(alphabet))
}

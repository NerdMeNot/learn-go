// Two strings that print the same, and two emoji a person would call "the same one".
package main

import (
	"fmt"

	"github.com/agnivade/levenshtein"
	"golang.org/x/text/unicode/norm"
)

func main() {
	composed := "caf\u00e9"    // é as one code point
	decomposed := "cafe\u0301" // e, then a combining acute accent

	fmt.Println("looks like:", composed, decomposed)
	fmt.Println("equal:     ", composed == decomposed)
	fmt.Println("distance:  ", levenshtein.ComputeDistance(composed, decomposed))

	a, b := norm.NFC.String(composed), norm.NFC.String(decomposed)
	fmt.Println("after NFC: ", levenshtein.ComputeDistance(a, b))
	fmt.Println()

	thumbs := "\U0001F44D"
	thumbsBrown := "\U0001F44D\U0001F3FE" // thumbs up, then a skin tone modifier
	family := "\U0001F468\u200D\U0001F469\u200D\U0001F467"
	fmt.Println("thumbs up, thumbs up with a skin tone:", thumbs, thumbsBrown, levenshtein.ComputeDistance(thumbs, thumbsBrown))
	fmt.Println("one person, a family of three:        ", "\U0001F468", family, levenshtein.ComputeDistance("\U0001F468", family))
}

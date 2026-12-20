package main

import (
	"fmt"
	"strings"
)

func main() {
	key, value, found := strings.Cut("url=https://x.dev/?a=1", "=")
	fmt.Printf("%q %q %v\n", key, value, found) // cut at the first "=" only

	_, _, found = strings.Cut("no equals sign", "=")
	fmt.Println("found:", found)

	rest, ok := strings.CutPrefix("Bearer abc123", "Bearer ")
	fmt.Printf("%q %v\n", rest, ok)

	for line := range strings.Lines("one\ntwo\nthree") {
		fmt.Printf("%q ", line) // each line keeps its "\n"
	}
	fmt.Println()
}

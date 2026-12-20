package main

import (
	"fmt"

	"github.com/sahilm/fuzzy"
)

func main() {
	// Letters in order, with anything allowed in between. Nothing else.
	for _, pattern := range []string{"pyton", "pthn", "PYTHON", "pythno"} {
		fmt.Printf("%-8q finds python: %v\n", pattern, len(fuzzy.Find(pattern, []string{"python"})) == 1)
	}
}

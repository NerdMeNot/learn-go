// Command wc prints how often each word of its arguments appears.
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"example.com/wordcount"
)

func main() {
	counts := wordcount.Count(strings.Join(os.Args[1:], " "))
	for _, w := range slices.Sorted(maps.Keys(counts)) {
		fmt.Println(w, counts[w])
	}
}

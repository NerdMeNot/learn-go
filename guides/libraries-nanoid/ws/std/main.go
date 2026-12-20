// Go's own crypto/rand.Text: random, URL-safe-ish text with nothing to install.
package main

import (
	"crypto/rand"
	"fmt"
	"slices"
)

func main() {
	var ids []string
	for range 5 {
		ids = append(ids, rand.Text())
	}
	for _, id := range ids {
		fmt.Println(id, len(id))
	}
	fmt.Println("sorted as generated?", slices.IsSorted(ids))
}

// Make some IDs, count their bits, and ask whether they sort in the order we made them.
package main

import (
	"fmt"
	"math"
	"slices"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

func main() {
	var ids []string
	for range 5 {
		ids = append(ids, gonanoid.Must())
	}
	for _, id := range ids {
		fmt.Println(id, len(id))
	}
	fmt.Println("sorted as generated?", slices.IsSorted(ids))

	fmt.Println()
	short := gonanoid.Must(10)
	fmt.Println("ten characters:", short)

	// No I or O, so nobody reads one as a 1 or a 0.
	code, err := gonanoid.Generate("0123456789ABCDEFGHJKLMNPQRSTUVWXYZ", 8)
	fmt.Println("a code to read out loud:", code, err)

	fmt.Printf("\n21 characters of 64 symbols: %.0f bits\n", 21*math.Log2(64))
	fmt.Printf("8 characters of 34 symbols:  %.1f bits\n", 8*math.Log2(34))
}

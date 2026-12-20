// Ten thousand six-digit codes. How many came out twice?
package main

import (
	"fmt"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

func main() {
	const n, size = 10000, 6
	seen := map[string]bool{}
	repeats := 0
	for range n {
		code := gonanoid.MustGenerate("0123456789", size)
		if seen[code] {
			repeats++
		}
		seen[code] = true
	}
	fmt.Printf("%d codes of %d digits, %d distinct, %d repeats\n", n, size, len(seen), repeats)

	// The birthday estimate: about n*n / (2 * possibilities) repeats.
	const possibilities = 1_000_000
	fmt.Printf("the estimate n*n/(2*%d) says about %.0f\n", possibilities, float64(n)*float64(n)/(2*possibilities))
}

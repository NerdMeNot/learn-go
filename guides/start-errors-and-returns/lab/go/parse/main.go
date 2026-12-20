// Parse a number from input, and report the failure.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, s := range []string{"42", "forty-two"} {
		n, err := strconv.Atoi(s)
		if err != nil {
			fmt.Printf("%q: failed: %v\n", s, err)
			continue
		}
		fmt.Printf("%q: got %d\n", s, n)
	}
}

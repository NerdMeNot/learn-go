// A distance of 65536, on the version before the fix.
package main

import (
	"fmt"
	"strings"

	"github.com/agnivade/levenshtein"
)

func main() {
	for _, n := range []int{65535, 65536, 65537, 70000} {
		fmt.Printf("x against %d y's: %d\n", n, levenshtein.ComputeDistance("x", strings.Repeat("y", n)))
	}
}

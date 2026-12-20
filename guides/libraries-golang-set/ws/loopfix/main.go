// The same job as loop/, but ToSlice takes a copy first, so nothing holds the lock while we Add.
package main

import (
	"fmt"

	mapset "github.com/deckarep/golang-set/v3"
)

func main() {
	s := mapset.NewSet(1, 5, 9)
	for _, n := range s.ToSlice() {
		s.Add(n + 1)
	}
	fmt.Println("done:", mapset.Sorted(s))
}

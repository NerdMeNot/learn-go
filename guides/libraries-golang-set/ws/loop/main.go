// Add the neighbours of every number to the set while looping over it.
package main

import (
	"fmt"

	mapset "github.com/deckarep/golang-set/v3"
)

func main() {
	s := mapset.NewSet(1, 5, 9)
	fmt.Println("looping over", s.Cardinality(), "numbers and adding a neighbour for each")
	s.Each(func(n int) bool {
		s.Add(n + 1)
		return false
	})
	fmt.Println("done:", mapset.Sorted(s))
}

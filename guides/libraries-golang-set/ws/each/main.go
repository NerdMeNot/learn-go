// Each calls your function for every element, but what does it do with the bool you return?
package main

import (
	"fmt"

	mapset "github.com/deckarep/golang-set/v3"
)

func main() {
	s := mapset.NewSet(10, 20, 30, 40)

	visited := 0
	s.Each(func(n int) bool {
		visited++
		return true // "yes, carry on", surely
	})
	fmt.Println("returning true: visited", visited, "of", s.Cardinality())

	visited = 0
	s.Each(func(n int) bool {
		visited++
		return false
	})
	fmt.Println("returning false: visited", visited, "of", s.Cardinality())

	// Elements wraps Each for range-over-func, and flips the bool for you.
	visited = 0
	for range mapset.Elements(s) {
		visited++
	}
	fmt.Println("for range Elements(s): visited", visited, "of", s.Cardinality())
}

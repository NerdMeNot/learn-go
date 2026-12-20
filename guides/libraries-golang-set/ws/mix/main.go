// A set from NewSet and a set from NewThreadUnsafeSet are both mapset.Set[string].
package main

import (
	"fmt"

	mapset "github.com/deckarep/golang-set/v3"
)

func main() {
	team := mapset.NewSet("ada", "bo")
	guests := mapset.NewThreadUnsafeSet("cy", "di")

	fmt.Println("both fit the same interface:", team.Cardinality(), guests.Cardinality())
	everyone := team.Union(guests)
	fmt.Println("everyone:", mapset.Sorted(everyone))
}

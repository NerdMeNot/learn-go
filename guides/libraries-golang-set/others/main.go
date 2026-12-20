// The same one-liner against golang-set v2.9.0, so its dependencies show up in go list.
package main

import (
	"fmt"

	mapset "github.com/deckarep/golang-set/v2"
)

func main() {
	s := mapset.NewSet("a", "b")
	fmt.Println(s.Cardinality())
}

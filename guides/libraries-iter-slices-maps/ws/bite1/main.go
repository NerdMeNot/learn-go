// The order of maps.Keys.
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{"ada": 36, "bob": 41, "cleo": 29, "dev": 33, "eve": 50, "fay": 27}

	first := slices.Collect(maps.Keys(ages))
	same := true
	for range 1000 {
		if !slices.Equal(first, slices.Collect(maps.Keys(ages))) {
			same = false
		}
	}
	fmt.Println("same order 1000 times:", same)
	fmt.Println("slices.Sorted:", slices.Sorted(maps.Keys(ages)))
}

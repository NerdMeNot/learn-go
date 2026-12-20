package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []string{"a", "b", "c"}
	s = slices.Insert(s, 5, "z") // there is no index 5 to insert before
	fmt.Println(s)
}

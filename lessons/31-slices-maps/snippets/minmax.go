package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("min(3, 5, 1):", min(3, 5, 1))
	fmt.Println("max(\"ana\", \"bo\"):", max("ana", "bo"))

	hours := []int{32, 40, 18}
	fmt.Println("fewest hours:", slices.Min(hours))
	fmt.Println("most hours:  ", slices.Max(hours))
}

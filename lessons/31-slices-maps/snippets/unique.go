package main

import (
	"fmt"
	"slices"
)

func main() {
	// Who worked each day this week.
	worked := []string{"bo", "ana", "bo", "bo", "cy", "ana"}
	fmt.Println("Compact alone:     ", slices.Compact(slices.Clone(worked)))

	who := slices.Clone(worked)
	slices.Sort(who)
	who = slices.Compact(who) // sorted first, so repeats are neighbours
	fmt.Println("Sort, then Compact:", who)
	fmt.Println("worked, untouched: ", worked)
}

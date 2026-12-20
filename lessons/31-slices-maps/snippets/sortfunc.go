package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Member struct {
	Name   string
	Shifts int
}

func main() {
	team := []Member{{"di", 3}, {"bo", 5}, {"cy", 1}, {"ana", 3}}
	// Most shifts first. Same number of shifts? Then by name.
	slices.SortFunc(team, func(a, b Member) int {
		return cmp.Or(
			cmp.Compare(b.Shifts, a.Shifts),
			cmp.Compare(a.Name, b.Name),
		)
	})
	for _, m := range team {
		fmt.Println(m.Name, m.Shifts)
	}
}

package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Player struct {
	Name  string
	Score int
}

func main() {
	players := []Player{{"cy", 70}, {"ana", 90}, {"bo", 70}, {"di", 85}}
	// Highest score first; equal scores by name.
	slices.SortFunc(players, func(a, b Player) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Name, b.Name))
	})
	fmt.Println("ranked:", players)

	scores := []int{70, 90, 70, 85}
	slices.Sort(scores)
	fmt.Println("sorted:", scores)
	i, found := slices.BinarySearch(scores, 85)
	fmt.Println("85 at index", i, found)
	fmt.Println("has 100?", slices.Contains(scores, 100))
	fmt.Println("min, max:", slices.Min(scores), slices.Max(scores))
	fmt.Println("unique:", slices.Compact(scores))

	ages := map[string]int{"cy": 41, "ana": 30, "bo": 25}
	fmt.Println("keys:", slices.Sorted(maps.Keys(ages)))
}

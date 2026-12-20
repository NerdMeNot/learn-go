package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	team := []string{"ana", "bo", "cy", "di"}

	fmt.Println("is cy on it?", slices.Contains(team, "cy"))
	fmt.Println("where is cy?", slices.Index(team, "cy"))
	fmt.Println("where is eve?", slices.Index(team, "eve"))

	startsWithD := func(name string) bool { return strings.HasPrefix(name, "d") }
	fmt.Println("first d name at:", slices.IndexFunc(team, startsWithD))
	fmt.Println("any d name?", slices.ContainsFunc(team, startsWithD))

	fmt.Println("same list?", slices.Equal(team, []string{"ana", "bo", "cy", "di"}))
}

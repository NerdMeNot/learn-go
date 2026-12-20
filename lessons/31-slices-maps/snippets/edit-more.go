package main

import (
	"fmt"
	"slices"
)

func main() {
	team := []string{"ana", "bo", "cy", "di", "eve"}

	team = slices.DeleteFunc(team, func(name string) bool { return len(name) == 2 })
	fmt.Println("DeleteFunc:", team)

	team = slices.Replace(team, 0, 1, "zed") // team[0:1] becomes "zed"
	fmt.Println("Replace:   ", team)
}

package main

import (
	"fmt"
	"slices"
)

func main() {
	team := []string{"ana", "bo", "cy", "di"}

	team = slices.Delete(team, 1, 2) // remove from index 1, up to but not including 2
	fmt.Println("bo left:", team)

	team = slices.Insert(team, 1, "eve") // put eve in at index 1
	fmt.Println("eve joined:", team)
}

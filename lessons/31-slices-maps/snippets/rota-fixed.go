package main

import (
	"fmt"
	"slices"
)

func main() {
	team := []string{"ana", "bo", "cy", "di"}
	rota := slices.Delete(slices.Clone(team), 1, 2) // delete from a copy

	fmt.Printf("rota: %q\n", rota)
	fmt.Printf("team: %q\n", team)
}

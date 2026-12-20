package main

import (
	"fmt"
	"slices"
)

func main() {
	team := []string{"ana", "bo", "cy", "di"}
	// Delete from a copy: Delete works in place, on the slice it is given.
	rota := slices.Delete(slices.Clone(team), 1, 2)
	fmt.Printf("rota: %q\n", rota)
	fmt.Printf("team: %q\n", team)
}

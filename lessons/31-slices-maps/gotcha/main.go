package main

import (
	"fmt"
	"slices"
)

func main() {
	team := []string{"ana", "bo", "cy", "di"}
	// Everyone but bo, for this week's rota. The team list stays as it is... or does it?
	rota := slices.Delete(team, 1, 2)
	fmt.Printf("rota: %q\n", rota)
	fmt.Printf("team: %q\n", team)
}

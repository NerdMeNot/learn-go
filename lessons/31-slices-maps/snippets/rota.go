package main

import (
	"fmt"
	"slices"
)

func main() {
	team := []string{"ana", "bo", "cy", "di"}
	rota := slices.Delete(team, 1, 2) // this week's rota: everyone but bo

	fmt.Printf("rota: %q\n", rota)
	fmt.Printf("team: %q\n", team)
	fmt.Println("rota len and cap:", len(rota), cap(rota))
	fmt.Println("team len and cap:", len(team), cap(team))
}

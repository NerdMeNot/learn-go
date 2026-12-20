package main

import "fmt"

type Player struct {
	Name  string
	Score int
}

func main() {
	team := []Player{{"ana", 10}, {"bo", 20}}

	for _, p := range team {
		p.Score += 5 // p is a copy of the element
	}
	fmt.Println("after range by value:", team)

	for i := range team {
		team[i].Score += 5 // writes the element itself
	}
	fmt.Println("after range by index:", team)
}

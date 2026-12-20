package main

import "fmt"

type Player struct {
	Name  string
	Score int
}

func add(score *int, n int) {
	*score += n
}

func main() {
	team := []Player{{"ana", 0}, {"bo", 0}}
	add(&team[1].Score, 5) // a pointer to one field of one element
	fmt.Println("team:", team)
}

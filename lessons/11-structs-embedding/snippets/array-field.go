package main

import "fmt"

type Board struct {
	Cells [3]int   // an array: stored inside the struct
	Moves []string // a slice: points at storage elsewhere
}

func main() {
	a := Board{Cells: [3]int{1, 2, 3}, Moves: []string{"e4"}}
	b := a
	b.Cells[0] = 99
	b.Moves[0] = "d4"
	fmt.Println("a.Cells:", a.Cells, " a.Moves:", a.Moves)
	fmt.Println("b.Cells:", b.Cells, " b.Moves:", b.Moves)
}

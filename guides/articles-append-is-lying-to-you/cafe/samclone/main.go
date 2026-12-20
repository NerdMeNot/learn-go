package main

import (
	"fmt"
	"slices"
	"strings"

	"example.com/cafe/menu"
)

func main() {
	lunch := menu.Read("lunch.txt")

	// Sam is allergic to nuts. Sam gets everything except the last dish.
	sam := slices.Clone(lunch[:3])
	fmt.Println("Sam's lunch:  ", strings.Join(sam, ", "))

	printBoard(lunch)

	fmt.Println("Sam's lunch:  ", strings.Join(sam, ", "))
}

// printBoard writes the menu on the board by the door.
func printBoard(dishes []string) {
	slices.Sort(dishes) // it looks nicer in alphabetical order
	fmt.Println("on the board: ", strings.Join(dishes, ", "))
}

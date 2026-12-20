package main

import (
	"fmt"
	"strings"

	"example.com/cafe/menu"
)

func main() {
	lunch := menu.Read("lunch.txt")

	vegetarian := append(lunch, "mushroom risotto")
	everyoneElse := append(lunch, "roast chicken")

	fmt.Println("vegetarian:   ", strings.Join(vegetarian, ", "))
	fmt.Println("everyone else:", strings.Join(everyoneElse, ", "))
}

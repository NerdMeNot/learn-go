package main

import "fmt"

type Author struct{ Name string }
type Publisher struct{ Name string }

type Book struct {
	Author
	Publisher
}

func main() {
	b := Book{Author{"Le Guin"}, Publisher{"Ace"}}
	fmt.Println(b.Author.Name) // fine: says which one
	fmt.Println(b.Name)
}

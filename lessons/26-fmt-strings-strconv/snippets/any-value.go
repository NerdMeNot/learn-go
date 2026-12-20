package main

import "fmt"

type Item struct {
	Name  string
	Count int
}

func main() {
	item := Item{"apples", 3}

	fmt.Printf("%v\n", item)
	fmt.Printf("%+v\n", item)
	fmt.Printf("%T\n", item)
}

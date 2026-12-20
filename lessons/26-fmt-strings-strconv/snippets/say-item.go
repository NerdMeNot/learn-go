package main

import "fmt"

type Item struct {
	Name  string
	Count int
}

func (i Item) String() string {
	return fmt.Sprintf("%d x %s", i.Count, i.Name)
}

func main() {
	item := Item{"apples", 3}

	fmt.Println(item)
	fmt.Printf("in the basket: %v\n", item)
}

package main

import "fmt"

type Item struct {
	Name  string
	Count int
}

func (i Item) String() string {
	return fmt.Sprintf("in the basket: %v", i)
}

func main() {
	item := Item{"apples", 3}
	fmt.Println(item.Name) // nothing has called String yet
}

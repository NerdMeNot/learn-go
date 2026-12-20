package main

import (
	"errors"
	"fmt"
)

func borrow(title string) error {
	if title == "Dune" {
		return errors.New("that book is already on loan")
	}
	return nil // nil: nothing went wrong
}

func main() {
	fmt.Println(borrow("Emma"))
	fmt.Println(borrow("Dune"))
}

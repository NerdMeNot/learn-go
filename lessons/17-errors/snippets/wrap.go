package main

import (
	"errors"
	"fmt"
)

var ErrOnLoan = errors.New("already on loan")

func take(title string) error {
	return ErrOnLoan
}

func borrow(title string) error {
	if err := take(title); err != nil {
		return fmt.Errorf("borrow %q: %w", title, err)
	}
	return nil
}

func main() {
	err := borrow("Dune")
	fmt.Println(err)
	fmt.Println("== says:       ", err == ErrOnLoan)
	fmt.Println("errors.Is says:", errors.Is(err, ErrOnLoan))
}

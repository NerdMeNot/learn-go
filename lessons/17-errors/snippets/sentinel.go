package main

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound = errors.New("no such book")
	ErrOnLoan   = errors.New("already on loan")
)

func borrow(title string) error {
	switch title {
	case "Emma":
		return nil
	case "Dune":
		return ErrOnLoan
	}
	return ErrNotFound
}

func main() {
	err := borrow("Dune")
	switch {
	case errors.Is(err, ErrOnLoan):
		fmt.Println("Shall I reserve it for you?")
	case errors.Is(err, ErrNotFound):
		fmt.Println("Let me check another branch.")
	}
}

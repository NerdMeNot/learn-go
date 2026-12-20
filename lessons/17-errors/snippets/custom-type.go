package main

import (
	"errors"
	"fmt"
)

// LoanError says which book is out, and for how much longer.
type LoanError struct {
	Title string
	Days  int
}

func (e *LoanError) Error() string { return e.Title + " is on loan" }

func borrow(title string) error {
	return fmt.Errorf("borrow: %w", &LoanError{Title: title, Days: 3})
}

func main() {
	err := borrow("Dune")
	fmt.Println(err)

	var loan *LoanError
	if errors.As(err, &loan) {
		fmt.Println("back in", loan.Days, "days")
	}
}

package main

import (
	"errors"
	"fmt"
)

var ErrOnLoan = errors.New("already on loan")

func main() {
	wrapped := fmt.Errorf("borrow: %w", ErrOnLoan)
	copied := fmt.Errorf("borrow: %v", ErrOnLoan)

	fmt.Println(wrapped)
	fmt.Println(copied)
	fmt.Println("wrapped:", errors.Is(wrapped, ErrOnLoan))
	fmt.Println("copied: ", errors.Is(copied, ErrOnLoan))
}

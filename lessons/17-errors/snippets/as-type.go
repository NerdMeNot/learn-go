package main

import (
	"errors"
	"fmt"
)

type LoanError struct{ Days int }

func (e *LoanError) Error() string { return "on loan" }

func main() {
	err := fmt.Errorf("borrow: %w", &LoanError{Days: 3})

	if loan, ok := errors.AsType[*LoanError](err); ok {
		fmt.Println("back in", loan.Days, "days")
	}
}

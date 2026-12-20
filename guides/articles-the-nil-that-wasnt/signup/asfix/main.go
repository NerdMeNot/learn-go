package main

import (
	"errors"
	"fmt"
	"os"
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func validate(email string) error {
	var problem *ValidationError
	if email == "" {
		problem = &ValidationError{"please enter your email"}
	}
	return problem
}

func main() {
	err := validate(os.Args[1])

	var problem *ValidationError
	if errors.As(err, &problem) {
		fmt.Println("signup failed:", problem.Message)
		return
	}
	fmt.Println("welcome!")
}

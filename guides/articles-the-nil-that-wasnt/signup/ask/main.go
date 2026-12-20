package main

import "fmt"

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
	err := validate("gopher@example.com")

	fmt.Printf("err prints as   %v\n", err)
	fmt.Printf("err == nil is   %v\n", err == nil)
	fmt.Printf("err's type is   %T\n", err)
}

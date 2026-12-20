package main

import (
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
	if err != nil {
		fmt.Println("signup failed:", err)
		return
	}
	fmt.Println("welcome!")
}

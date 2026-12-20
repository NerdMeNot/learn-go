package main

import (
	"fmt"
	"os"
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func validate(email string) error {
	if email == "" {
		return &ValidationError{"please enter your email"}
	}
	return nil
}

func main() {
	err := validate(os.Args[1])
	if err != nil {
		fmt.Println("signup failed:", err)
		return
	}
	fmt.Println("welcome!")
}

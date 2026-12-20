// Mistake: returning a nil *ValidationError as an error.
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return e.Field + " is required" }

func validate(name string) error {
	var verr *ValidationError
	if name == "" {
		verr = &ValidationError{Field: "name"}
	}
	return verr
}

func main() {
	err := validate("ana")
	if err != nil {
		fmt.Println("invalid:", err)
		return
	}
	fmt.Println("valid")
}

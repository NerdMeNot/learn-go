// The TypeScript habit: a function returns null when there is no error.
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func validate(name string) error {
	var err *ValidationError
	if name == "" {
		err = &ValidationError{Field: "name"}
	}
	return err
}

func main() {
	err := validate("ana")
	fmt.Println("err == nil:", err == nil)
	if err != nil {
		fmt.Println("failed:", err)
	}
}

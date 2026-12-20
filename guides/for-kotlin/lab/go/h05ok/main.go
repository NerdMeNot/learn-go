// The Go way: return nil itself, not a nil pointer of your error type.
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func validate(name string) error {
	if name == "" {
		return &ValidationError{Field: "name"}
	}
	return nil
}

func main() {
	fmt.Println("err == nil:", validate("ana") == nil)
	fmt.Println("failed:", validate(""))
}

package main

import (
	"errors"
	"fmt"
)

var (
	ErrNoName  = errors.New("name is required")
	ErrBadAge  = errors.New("age must be positive")
	ErrNoEmail = errors.New("email is required")
)

func validate(name string, age int, email string) error {
	var errs []error
	if name == "" {
		errs = append(errs, ErrNoName)
	}
	if age <= 0 {
		errs = append(errs, ErrBadAge)
	}
	if email == "" {
		errs = append(errs, ErrNoEmail)
	}
	return errors.Join(errs...) // nil when errs is empty
}

func main() {
	err := validate("", -1, "ana@example.com")
	fmt.Println(err)
	fmt.Println("has ErrBadAge:", errors.Is(err, ErrBadAge))
	fmt.Println("has ErrNoEmail:", errors.Is(err, ErrNoEmail))
	fmt.Println("valid input gives nil:", validate("ana", 30, "ana@example.com") == nil)
}

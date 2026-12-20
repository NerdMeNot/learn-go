package main

import (
	"errors"
	"fmt"
)

type AgeError struct{ Age int }

func (e *AgeError) Error() string { return fmt.Sprintf("age %d is out of range", e.Age) }

// checkAge returns the error interface, so its nil is a real nil error.
func checkAge(age int) error {
	if age < 0 || age > 150 {
		return &AgeError{Age: age}
	}
	return nil
}

type User struct {
	Name string
	Age  int
}

func validate(u User) error {
	if u.Name == "" {
		return errors.New("name is empty")
	}
	if u.Age == 0 {
		return nil // the age is optional
	}
	return checkAge(u.Age)
}

func main() {
	err := validate(User{Name: "Ana", Age: 30})
	if err != nil {
		fmt.Println("invalid:", err)
		return
	}
	fmt.Println("valid")
}

package main

import (
	"errors"
	"fmt"
)

var ErrNoUser = errors.New("User not found.")

func findUser(name string) error {
	return ErrNoUser
}

func main() {
	err := fmt.Errorf("load profile: %w", findUser("ana"))
	fmt.Println("error:", err)
	fmt.Println("as a log line: request failed:", err)
}

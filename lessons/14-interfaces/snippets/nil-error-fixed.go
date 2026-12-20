package main

import "fmt"

type SendError struct{ Reason string }

func (e *SendError) Error() string { return e.Reason }

// The result is now error, so return nil means an empty interface.
func check(msg string) error {
	if msg == "" {
		return &SendError{"empty message"}
	}
	return nil
}

func send(msg string) error {
	return check(msg)
}

func main() {
	err := send("rent is due")
	if err != nil {
		fmt.Println("failed:", err)
		return
	}
	fmt.Println("sent")
}

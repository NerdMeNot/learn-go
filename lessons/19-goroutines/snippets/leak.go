package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

func fetchUser(name string) string { return "user " + name }

// handle starts fetching the user at once, then checks the request.
func handle(name string) error {
	user := make(chan string) // unbuffered: a send waits until someone receives
	go func() {
		user <- fetchUser(name)
	}()
	if strings.TrimSpace(name) == "" {
		return errors.New("empty name") // nobody will ever receive from user
	}
	fmt.Println("found", <-user)
	return nil
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 100 {
		handle(" ") // every call fails the check
	}
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

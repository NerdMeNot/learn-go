package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"
)

func fetchUser(name string) string { return "user " + name }

func handle(name string) error {
	user := make(chan string, 1) // room for the one result: the send never waits
	go func() {
		user <- fetchUser(name)
	}()
	if strings.TrimSpace(name) == "" {
		return errors.New("empty name") // the goroutine still finishes
	}
	fmt.Println("found", <-user)
	return nil
}

// settled waits up to a second for finishing goroutines to exit, then counts.
func settled() int {
	for range 100 {
		if runtime.NumGoroutine() == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	return runtime.NumGoroutine()
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 100 {
		handle(" ")
	}
	fmt.Println("goroutines after:", settled())
}

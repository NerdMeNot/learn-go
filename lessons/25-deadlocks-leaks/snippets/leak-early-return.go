package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

// lines sends the lines of a file, one by one.
func lines() <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range []string{"ok", "ok", "BAD", "ok", "ok"} {
			out <- l // blocks until someone receives
		}
	}()
	return out
}

func check() error {
	for l := range lines() {
		if l == "BAD" {
			return errors.New("bad line") // stops receiving; the sender is still waiting
		}
	}
	return nil
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 10 {
		_ = check()
	}
	time.Sleep(50 * time.Millisecond) // give finished goroutines time to exit
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

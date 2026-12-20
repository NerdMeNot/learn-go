package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

var (
	mu     sync.Mutex
	inside int
)

func enter() error {
	mu.Lock()
	if inside >= 2 {
		return errors.New("sorry, we're full") // the lock is never given back
	}
	inside++
	mu.Unlock()
	return nil
}

func main() {
	enter()
	enter()
	fmt.Println(enter()) // full

	done := make(chan error)
	for range 3 { // three more visitors, each in a goroutine
		go func() { done <- enter() }()
	}
	select {
	case err := <-done:
		fmt.Println("someone got an answer:", err)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("no answer in 500ms")
	}
	fmt.Println("goroutines stuck in Lock:", runtime.NumGoroutine()-1)
}

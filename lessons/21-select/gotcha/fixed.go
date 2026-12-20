package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

func search(query string) string {
	time.Sleep(200 * time.Millisecond) // a slow backend
	return "results for " + query
}

// searchWithTimeout gives up after limit and returns an error instead.
func searchWithTimeout(query string, limit time.Duration) (string, error) {
	ch := make(chan string, 1) // room for the answer, read or not
	go func() { ch <- search(query) }()
	select {
	case r := <-ch:
		return r, nil
	case <-time.After(limit):
		return "", errors.New("search timed out")
	}
}

func main() {
	fmt.Println("goroutines at start:", runtime.NumGoroutine())
	for _, q := range []string{"go", "select", "timeout"} {
		_, err := searchWithTimeout(q, 50*time.Millisecond)
		fmt.Println(q+":", err)
	}
	time.Sleep(time.Second) // long after every search has finished
	fmt.Println("goroutines a second later:", runtime.NumGoroutine())
}

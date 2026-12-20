package main

import (
	"fmt"
	"runtime"
	"time"
)

func query(replica string) string {
	return "result from " + replica
}

// first asks every replica and returns the first answer.
func first(replicas []string) string {
	// Room for every answer: a sender never waits, even when nobody reads its answer.
	ch := make(chan string, len(replicas))
	for _, r := range replicas {
		go func() { ch <- query(r) }()
	}
	return <-ch
}

func main() {
	replicas := []string{"a", "b", "c"}
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 5 {
		first(replicas)
	}
	time.Sleep(50 * time.Millisecond) // give finished goroutines time to exit
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

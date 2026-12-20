package main

import (
	"fmt"
	"runtime"
	"time"
)

// first asks every server and returns the first answer.
func first(servers []string) string {
	ch := make(chan string, len(servers)) // room for every answer
	for _, s := range servers {
		go func() { ch <- "answer from " + s }()
	}
	return <-ch
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 5 {
		first([]string{"a", "b", "c"})
	}
	time.Sleep(50 * time.Millisecond) // give finished goroutines time to exit
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

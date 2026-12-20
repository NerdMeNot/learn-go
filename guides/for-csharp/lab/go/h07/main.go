package main

import (
	"fmt"
	"time"
)

func square(n int) int {
	time.Sleep(time.Duration(10*n) * time.Millisecond)
	return n * n
}

// `go f()` starts f and gives back nothing: no Task, no result, nothing to await.
// main does not wait, and when main returns the program ends.
func main() {
	results := make([]int, 3)
	for i := range 3 {
		go func() { results[i] = square(i + 1) }()
	}
	fmt.Println("results:", results)
}

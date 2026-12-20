package main

import "fmt"

func check(name string) string { return name + ": ok" }

func main() {
	results := make(chan string)
	go func() { // the sender runs in its own goroutine
		for _, name := range []string{"ana", "ben"} {
			results <- check(name) // each send waits for the loop below to receive
		}
		close(results)
	}()

	for r := range results {
		fmt.Println(r)
	}
}

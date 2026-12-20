package main

import "fmt"

func check(name string) string { return name + ": ok" }

func main() {
	results := make(chan string)
	for _, name := range []string{"ana", "ben"} {
		results <- check(name) // queue the result for later
	}
	close(results)

	for r := range results {
		fmt.Println(r)
	}
}

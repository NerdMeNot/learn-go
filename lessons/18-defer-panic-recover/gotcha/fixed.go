package main

import "fmt"

func process(items []string) {
	count := 0
	// A function literal reads count when it runs, at return.
	defer func() { fmt.Println("processed", count, "items") }()

	for _, item := range items {
		fmt.Println("item:", item)
		count++
	}
}

func main() {
	process([]string{"a", "b", "c"})
}

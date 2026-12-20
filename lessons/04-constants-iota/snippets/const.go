package main

import "fmt"

const maxRetries = 3

func main() {
	for attempt := 1; attempt <= maxRetries; attempt++ {
		fmt.Println("attempt", attempt, "of", maxRetries)
	}
}

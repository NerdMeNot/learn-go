package main

import "fmt"

func square(n int, results chan<- int) {
	results <- n * n
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	results := make(chan int)

	// Each goroutine owns its number and hands back a result. No variable is shared,
	// so there is nothing to lock.
	for _, n := range nums {
		go square(n, results)
	}

	sum := 0
	for range nums {
		sum += <-results
	}
	fmt.Println("sum of squares:", sum)
}

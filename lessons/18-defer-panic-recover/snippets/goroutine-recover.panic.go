package main

import (
	"fmt"
	"sync"
)

func main() {
	defer func() {
		// This recover is in main's goroutine. The panic below is not.
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		var counts map[string]int
		counts["x"]++
	}()
	wg.Wait()
	fmt.Println("not reached")
}

package main

import (
	"fmt"
	"sync"
)

func main() {
	hits := map[string]int{}
	var wg sync.WaitGroup
	for _, page := range []string{"/home", "/about"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hits[page]++
		}()
	}
	wg.Wait()
	fmt.Println("pages:", len(hits))
}

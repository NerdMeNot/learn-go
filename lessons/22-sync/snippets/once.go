package main

import (
	"fmt"
	"sync"
)

func main() {
	var lights sync.Once
	var wg sync.WaitGroup
	for range 4 { // four doors, all opening at once
		wg.Go(func() {
			lights.Do(func() { fmt.Println("switching the lights on") })
		})
	}
	wg.Wait()
	fmt.Println("all four doors are open")
}

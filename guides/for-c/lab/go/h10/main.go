package main

import (
	"fmt"
	"sync"
)

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 1000000 {
				count++ // read, add, write: not atomic
			}
		})
	}
	wg.Wait()
	fmt.Println("count =", count, "(expected 2000000)")
}

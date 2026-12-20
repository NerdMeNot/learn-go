package main

import (
	"fmt"
	"sync"
)

func main() {
	visitors := 0
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				visitors++
			}
		})
	}
	wg.Wait()
	fmt.Println("visitors:", visitors)
}

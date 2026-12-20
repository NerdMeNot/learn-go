package main

import (
	"fmt"
	"sync"
)

func main() {
	visitors := 0
	var wg sync.WaitGroup
	for range 4 { // four doors
		wg.Go(func() {
			for range 100_000 {
				visitors++
			}
		})
	}
	wg.Wait()
	fmt.Println("visitors:", visitors)
}

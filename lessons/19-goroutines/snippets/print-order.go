package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() {
			fmt.Println("goroutine", i)
		})
	}
	wg.Wait()
}

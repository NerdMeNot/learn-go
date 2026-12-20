package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := range 3 {
		// The old `go func(n int) { ... }(i)` shape, moved into wg.Go.
		wg.Go(func(n int) {
			fmt.Println("job", n)
		}(i))
	}
	wg.Wait()
}

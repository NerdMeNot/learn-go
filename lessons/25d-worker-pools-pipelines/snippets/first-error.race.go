package main

import (
	"fmt"
	"sync"
)

func check(n int) error {
	if n%3 == 0 {
		return fmt.Errorf("check %d failed", n)
	}
	return nil
}

func main() {
	var firstErr error // shared by every goroutine
	var wg sync.WaitGroup
	for n := 1; n <= 9; n++ {
		wg.Go(func() {
			if err := check(n); err != nil && firstErr == nil {
				firstErr = err // read and write with no lock
			}
		})
	}
	wg.Wait()
	fmt.Println("an error:", firstErr != nil)
}

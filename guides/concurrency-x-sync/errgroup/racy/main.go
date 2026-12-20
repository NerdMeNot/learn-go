// The same idea with the mutex forgotten: every fetch fails, and each
// goroutine writes firstErr without a lock.
package main

import (
	"errors"
	"fmt"
	"sync"
)

func fetch(name string) error {
	return errors.New(name + ": 503 Service Unavailable")
}

func main() {
	var (
		wg       sync.WaitGroup
		firstErr error
	)
	for _, name := range []string{"a", "b", "c", "d"} {
		wg.Go(func() {
			if err := fetch(name); err != nil && firstErr == nil {
				firstErr = err // data race: no lock
			}
		})
	}
	wg.Wait()
	fmt.Println("an error:", firstErr != nil)
}

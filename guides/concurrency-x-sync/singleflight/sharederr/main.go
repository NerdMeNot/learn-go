// The result is shared, errors included: one failed lookup fails every
// caller that was waiting on it.
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

var calls atomic.Int32

func lookup() (any, error) {
	calls.Add(1)
	time.Sleep(50 * time.Millisecond)
	return nil, errors.New("db: connection reset")
}

func main() {
	var g singleflight.Group
	var wg sync.WaitGroup
	var failed atomic.Int32
	for range 5 {
		wg.Go(func() {
			if _, err, _ := g.Do("user:42", lookup); err != nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("lookups:", calls.Load(), "callers that got the error:", failed.Load())
}

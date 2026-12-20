// Forget drops the key while a call is in flight: the next caller starts a
// new call instead of joining the old one.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

var calls atomic.Int32

func lookup() (any, error) {
	n := calls.Add(1)
	time.Sleep(100 * time.Millisecond)
	return fmt.Sprintf("result of call %d", n), nil
}

func main() {
	var g singleflight.Group
	var wg sync.WaitGroup
	results := make([]string, 2)

	wg.Go(func() {
		v, _, _ := g.Do("config", lookup)
		results[0] = v.(string)
	})
	time.Sleep(20 * time.Millisecond) // the first call is now in flight

	g.Forget("config") // say the config just changed: do not reuse that call

	wg.Go(func() {
		v, _, _ := g.Do("config", lookup)
		results[1] = v.(string)
	})
	wg.Wait()

	fmt.Println("lookups:", calls.Load())
	fmt.Println("first caller got: ", results[0])
	fmt.Println("second caller got:", results[1])
}

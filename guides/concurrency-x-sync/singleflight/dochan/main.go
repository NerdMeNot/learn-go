// DoChan returns a channel, so a caller can stop waiting. The lookup itself
// is not canceled: it runs to the end for anyone else who wants it.
package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

var calls, finished atomic.Int32

func lookup() (any, error) {
	calls.Add(1)
	time.Sleep(200 * time.Millisecond)
	finished.Add(1)
	return "user 42", nil
}

func main() {
	var g singleflight.Group

	// An impatient caller: gives up after 50ms.
	select {
	case r := <-g.DoChan("user:42", lookup):
		fmt.Println("got", r.Val)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("caller 1: gave up after 50ms")
	}

	// A patient caller joins the call that is still in flight.
	r := <-g.DoChan("user:42", lookup)
	fmt.Printf("caller 2: got %q, shared: %v, err: %v\n", r.Val, r.Shared, r.Err)
	fmt.Println("lookups started:", calls.Load(), "finished:", finished.Load())
}

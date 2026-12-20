// The hand-written version: a WaitGroup, a mutex for the first error, and a
// cancel function so the other fetches stop once one has failed.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// fetch pretends to download a page: "b" fails fast, the others are slow
// and give up as soon as ctx is canceled.
func fetch(ctx context.Context, name string) (string, error) {
	if name == "b" {
		time.Sleep(10 * time.Millisecond)
		return "", errors.New("b: 503 Service Unavailable")
	}
	select {
	case <-time.After(time.Second):
		return "page " + name, nil
	case <-ctx.Done():
		return "", fmt.Errorf("%s: %w", name, ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	names := []string{"a", "b", "c", "d"}
	pages := make([]string, len(names))

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		all      []error
	)
	for i, name := range names {
		wg.Go(func() { // sync.WaitGroup.Go is new in Go 1.25
			page, err := fetch(ctx, name)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel() // tell the others to stop
				}
				all = append(all, err)
				mu.Unlock()
				return
			}
			pages[i] = page // each goroutine writes its own index: no lock needed
		})
	}
	wg.Wait()

	fmt.Println("first error:", firstErr)
	fmt.Println("errors seen:", len(all))
}

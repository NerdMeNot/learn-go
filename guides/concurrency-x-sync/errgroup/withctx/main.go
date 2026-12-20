// errgroup.WithContext: the first error cancels ctx, so the slow fetches
// stop instead of running for a second each.
package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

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
	start := time.Now()
	g, ctx := errgroup.WithContext(context.Background())

	var mu sync.Mutex
	var outcomes []string
	for _, name := range []string{"a", "b", "c", "d"} {
		g.Go(func() error {
			_, err := fetch(ctx, name)
			if err != nil {
				mu.Lock()
				outcomes = append(outcomes, err.Error())
				mu.Unlock()
			}
			return err
		})
	}
	err := g.Wait()

	slices.Sort(outcomes) // the goroutines finish in any order
	for _, o := range outcomes {
		fmt.Println(" ", o)
	}
	fmt.Println("Wait returned:", err)
	fmt.Println("cause:", context.Cause(ctx))
	fmt.Println("under 500ms:", time.Since(start) < 500*time.Millisecond)
}

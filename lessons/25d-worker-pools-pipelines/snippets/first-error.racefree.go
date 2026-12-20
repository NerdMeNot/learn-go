package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// group runs functions in goroutines. The first error cancels ctx for all of
// them, and Wait returns that error once every one has returned.
type group struct {
	cancel context.CancelCauseFunc
	wg     sync.WaitGroup
	once   sync.Once
	err    error
}

func withContext(parent context.Context) (*group, context.Context) {
	ctx, cancel := context.WithCancelCause(parent)
	return &group{cancel: cancel}, ctx
}

func (g *group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				g.cancel(err) // the others see ctx.Done(), and context.Cause(ctx) is err
			})
		}
	})
}

func (g *group) Wait() error {
	g.wg.Wait()
	g.cancel(nil) // release the context's resources
	return g.err
}

func main() {
	g, ctx := withContext(context.Background())
	var mu sync.Mutex
	var stopped []string

	g.Go(func() error {
		time.Sleep(20 * time.Millisecond)
		return errors.New("disk full")
	})
	for _, name := range []string{"a", "b", "c"} {
		g.Go(func() error {
			select {
			case <-time.After(5 * time.Second): // work that would take a long time
				return nil
			case <-ctx.Done():
				mu.Lock()
				stopped = append(stopped, name)
				mu.Unlock()
				return ctx.Err()
			}
		})
	}

	start := time.Now()
	err := g.Wait()
	fmt.Println("Wait returned:", err)
	fmt.Println("cause seen by the others:", context.Cause(ctx))
	fmt.Println("others stopped early:", len(stopped))
	fmt.Println("waited less than a second:", time.Since(start) < time.Second)
}

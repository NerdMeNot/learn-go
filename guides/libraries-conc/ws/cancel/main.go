// One task fails after 20ms. Do the other two hear about it?
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sourcegraph/conc/pool"
)

func run(label string, p *pool.ContextPool) {
	notes := make([]string, 2)

	p.Go(func(ctx context.Context) error {
		time.Sleep(20 * time.Millisecond)
		return errors.New("upstream said 500")
	})
	for i := range notes {
		p.Go(func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				notes[i] = "stopped early"
			case <-time.After(300 * time.Millisecond):
				notes[i] = "ran to the end"
			}
			return nil
		})
	}
	err := p.Wait()

	fmt.Println(label)
	fmt.Println("  Wait returned:", err)
	for i, note := range notes {
		fmt.Printf("  task %d: %s\n", i+1, note)
	}
}

func main() {
	ctx := context.Background()
	run("WithContext(ctx)", pool.New().WithContext(ctx))
	run("WithContext(ctx).WithCancelOnError()", pool.New().WithContext(ctx).WithCancelOnError())
}

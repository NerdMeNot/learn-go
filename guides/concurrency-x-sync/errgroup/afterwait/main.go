// A bug that compiles: the ctx from WithContext is reused after Wait.
// Wait cancels it even when every function succeeded.
package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func load(ctx context.Context, what string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("load %s: %w", what, err)
	}
	return nil
}

func main() {
	g, ctx := errgroup.WithContext(context.Background())
	g.Go(func() error { return load(ctx, "users") })
	g.Go(func() error { return load(ctx, "orders") })
	fmt.Println("Wait:", g.Wait())

	// Later in the same function, the shadowed ctx is still in scope.
	fmt.Println("after:", load(ctx, "report"))
}

package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ask asks one booking site, which takes a while to answer.
func ask(ctx context.Context, site string, takes time.Duration) error {
	select {
	case <-time.After(takes):
		fmt.Println(site, "answered")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func search(ctx context.Context) error {
	if err := ask(ctx, "the quick site", 10*time.Millisecond); err != nil {
		return err
	}
	return ask(ctx, "the slow site", 500*time.Millisecond)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := search(ctx)
	fmt.Println("search:", err)
	fmt.Println("out of time:", errors.Is(err, context.DeadlineExceeded))
}

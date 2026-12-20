package main

import (
	"context"
	"fmt"
	"time"
)

// process handles the jobs one by one, and stops as soon as ctx is done.
func process(ctx context.Context, jobs []string) error {
	for range jobs {
		select {
		case <-time.After(50 * time.Millisecond): // the work for one job
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := process(ctx, make([]string, 10))
	fmt.Println("err:", err)
	fmt.Println("stopped near the 100ms deadline:", time.Since(start) < 200*time.Millisecond)
}

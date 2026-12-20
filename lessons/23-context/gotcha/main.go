package main

import (
	"context"
	"fmt"
	"time"
)

// process handles the jobs one by one. It takes a context, as a Go function
// that does slow work should.
func process(ctx context.Context, jobs []string) error {
	for range jobs {
		time.Sleep(50 * time.Millisecond) // the work for one job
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

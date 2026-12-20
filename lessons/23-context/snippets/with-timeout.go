package main

import (
	"context"
	"fmt"
	"time"
)

// search checks one booking site after another until ctx says stop.
func search(ctx context.Context) error {
	for site := 1; ; site++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond): // asking one site
			fmt.Println("checked site", site)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	fmt.Println("search stopped:", search(ctx))
}

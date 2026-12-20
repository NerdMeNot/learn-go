package main

import (
	"context"
	"fmt"
	"time"
)

// checkSites stops as soon as ctx is done.
func checkSites(ctx context.Context) error {
	for site := 1; site <= 5; site++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond): // asking one site
			fmt.Println("checked site", site)
		}
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	fmt.Println("error:", checkSites(ctx))
}

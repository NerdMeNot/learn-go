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
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(250 * time.Millisecond)
		cancel() // the user closed the tab
	}()

	fmt.Println("search stopped:", search(ctx))
}

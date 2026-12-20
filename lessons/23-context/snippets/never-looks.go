package main

import (
	"context"
	"fmt"
	"time"
)

// checkSites takes a context, as slow work should.
func checkSites(ctx context.Context) error {
	for site := 1; site <= 5; site++ {
		time.Sleep(100 * time.Millisecond) // asking one site
		fmt.Println("checked site", site)
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	fmt.Println("error:", checkSites(ctx))
}

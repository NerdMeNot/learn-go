package main

import (
	"context"
	"fmt"
)

func fetch(ctx context.Context, url string) string {
	if ctx == nil {
		return "no context for " + url
	}
	return "fetched " + url
}

func main() {
	fmt.Println(fetch(nil, "/health"))
}

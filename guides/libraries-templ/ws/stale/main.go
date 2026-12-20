package main

import (
	"context"
	"os"
)

func main() {
	_ = hello("Ann").Render(context.Background(), os.Stdout)
	println()
}

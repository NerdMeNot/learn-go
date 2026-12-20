package main

import (
	"context"
	"fmt"
)

func main() {
	// The root of every context tree: never cancelled, no deadline, no values.
	ctx := context.Background()
	fmt.Println("ctx:", ctx)
	fmt.Println("Done() is nil (never closes):", ctx.Done() == nil)
	fmt.Println("Err():", ctx.Err())
	_, ok := ctx.Deadline()
	fmt.Println("has a deadline:", ok)

	// The same thing, under a name that says "a real context goes here later".
	fmt.Println("todo:", context.TODO())
}

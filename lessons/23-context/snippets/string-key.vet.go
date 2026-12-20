package main

import (
	"context"
	"fmt"
)

// Two pieces of code, written apart, that both chose the key "id".
func withUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, "id", id)
}

func withTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, "id", id)
}

func main() {
	ctx := withUserID(context.Background(), 7)
	ctx = withTraceID(ctx, "trace-9f2")

	// The user id is still in the chain, but the nearer "id" hides it.
	userID, ok := ctx.Value("id").(int)
	fmt.Println("user id:", userID, "found:", ok)
}

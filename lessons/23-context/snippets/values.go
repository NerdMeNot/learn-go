package main

import (
	"context"
	"fmt"
)

// An unexported key type: no other package can make a key equal to this one.
type ctxKey int

const requestIDKey ctxKey = 0

// WithRequestID and RequestID are the only way in and out, so the key stays private.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

func handle(ctx context.Context) {
	if id, ok := RequestID(ctx); ok {
		fmt.Println("handling request", id)
	} else {
		fmt.Println("handling a request with no id")
	}
}

func main() {
	ctx := WithRequestID(context.Background(), "req-42")
	handle(ctx)
	handle(context.Background())

	// A plain int 0 is not the key: the type is part of the key.
	fmt.Println("Value(0):", ctx.Value(0))
}

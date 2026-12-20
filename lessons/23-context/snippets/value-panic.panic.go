package main

import (
	"context"
	"fmt"
)

type ctxKey int

const userKey ctxKey = 0

func handle(ctx context.Context) {
	user := ctx.Value(userKey).(string) // the one-result assertion panics on nil
	fmt.Println("user:", user)
}

func main() {
	handle(context.WithValue(context.Background(), userKey, "ana"))
	handle(context.Background()) // a caller that forgot to set the user
}

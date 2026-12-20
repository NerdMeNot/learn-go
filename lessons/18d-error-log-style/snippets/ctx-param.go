package main

import (
	"context"
	"fmt"
)

// Store takes a context in each call, as the first parameter, named ctx.
type Store struct{}

func (s *Store) Get(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("get %s: %w", key, err)
	}
	return "value of " + key, nil
}

func main() {
	store := &Store{}

	ctx, cancel := context.WithCancel(context.Background())
	show(store.Get(ctx, "a"))
	cancel()

	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	show(store.Get(ctx2, "b"))
	show(store.Get(ctx, "c")) // the finished request's context still says so
}

func show(v string, err error) {
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ok:", v)
}

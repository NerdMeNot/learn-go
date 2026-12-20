package main

import (
	"context"
	"fmt"
)

// Store keeps the context it was made with: the pattern to avoid.
type Store struct {
	ctx context.Context
}

func (s *Store) Get(key string) (string, error) {
	if err := s.ctx.Err(); err != nil {
		return "", fmt.Errorf("get %s: %w", key, err)
	}
	return "value of " + key, nil
}

func main() {
	// The first request makes the store, and ends.
	ctx, cancel := context.WithCancel(context.Background())
	store := &Store{ctx: ctx}
	show(store.Get("a"))
	cancel()

	// Every later request, with a fresh context of its own, uses the old one.
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	_ = ctx2 // the store has no way to take it
	show(store.Get("b"))
}

func show(v string, err error) {
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ok:", v)
}

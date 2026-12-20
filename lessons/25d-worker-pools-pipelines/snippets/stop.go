package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func thumbnail(ctx context.Context, photo string) error {
	if photo == "notes.txt" {
		return errors.New("notes.txt is not a photo")
	}
	select {
	case <-time.After(5 * time.Second): // a slow one
		return nil
	case <-ctx.Done(): // told to stop
		return ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	start := time.Now()
	var wg sync.WaitGroup
	for _, photo := range []string{"dog.jpg", "notes.txt", "cake.jpg"} {
		wg.Go(func() {
			if err := thumbnail(ctx, photo); err != nil {
				cancel(err) // tell everyone else, and say why
			}
		})
	}
	wg.Wait()

	fmt.Println("stopped because:", context.Cause(ctx))
	fmt.Println("took under a second:", time.Since(start) < time.Second)
}

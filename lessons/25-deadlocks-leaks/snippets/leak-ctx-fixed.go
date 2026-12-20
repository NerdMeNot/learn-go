package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"
)

// lines sends the lines of a file, one by one, until ctx is done.
func lines(ctx context.Context) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range []string{"ok", "ok", "BAD", "ok", "ok"} {
			select {
			case out <- l:
			case <-ctx.Done(): // the receiver has gone: stop
				return
			}
		}
	}()
	return out
}

func check() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // runs on every return, and releases the sender
	for l := range lines(ctx) {
		if l == "BAD" {
			return errors.New("bad line")
		}
	}
	return nil
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 10 {
		_ = check()
	}
	time.Sleep(50 * time.Millisecond) // give finished goroutines time to exit
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

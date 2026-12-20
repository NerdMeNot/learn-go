package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/pprof"
	"time"
)

func lines() <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range []string{"ok", "BAD", "ok"} {
			out <- l
		}
	}()
	return out
}

func check() error {
	for l := range lines() {
		if l == "BAD" {
			return errors.New("bad line")
		}
	}
	return nil
}

func main() {
	for range 10 {
		_ = check()
	}
	time.Sleep(50 * time.Millisecond)
	// Only goroutines that can never wake up: their channel is unreachable from any
	// goroutine that could still run. Found by the garbage collector.
	pprof.Lookup("goroutineleak").WriteTo(os.Stdout, 1)
	fmt.Println("leaked:", pprof.Lookup("goroutineleak").Count())
}

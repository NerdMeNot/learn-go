package main

import (
	"errors"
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
	// Every goroutine, grouped by where it is: the 10 leaked senders show up as one line.
	pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)
}

package main

import (
	"context"
	"runtime/pprof"
)

func main() {
	results := make(chan int)
	for _, id := range []string{"17", "42"} {
		labels := pprof.Labels("handler", "checkout", "request", id)
		go pprof.Do(context.Background(), labels, func(context.Context) {
			results <- 1 // nobody ever receives: this goroutine is stuck
		})
	}
	pprof.Do(context.Background(), pprof.Labels("job", "main"), func(context.Context) {
		select {}
	})
}

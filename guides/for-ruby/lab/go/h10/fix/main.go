package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
)

var wg sync.WaitGroup

func numbers(ctx context.Context) <-chan int {
	ch := make(chan int)
	wg.Go(func() {
		for n := 0; ; n++ {
			select {
			case ch <- n:
			case <-ctx.Done(): // the receiver has gone: stop
				return
			}
		}
	})
	return ch
}

func firstEven() int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for n := range numbers(ctx) {
		if n > 0 && n%2 == 0 {
			return n
		}
	}
	return -1
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 3 {
		fmt.Println(firstEven())
	}
	wg.Wait() // every producer has returned
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

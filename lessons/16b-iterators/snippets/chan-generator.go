package main

import (
	"fmt"
	"runtime"
)

// count hands out numbers on a channel, from a goroutine of its own.
func count(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 1; i <= n; i++ {
			ch <- i
		}
	}()
	return ch
}

func main() {
	for range 5 {
		for v := range count(100) {
			if v == 3 {
				break // the sender is left blocked on its next send
			}
		}
	}
	fmt.Println("goroutines after 5 loops that break:", runtime.NumGoroutine())
}

package main

import (
	"fmt"
	"runtime"
)

// numbers is the Go shape of a PHP generator: a goroutine that sends on a channel.
func numbers() <-chan int {
	ch := make(chan int)
	go func() {
		for n := 0; ; n++ {
			ch <- n // blocks until someone receives
		}
	}()
	return ch
}

func firstEven() int {
	for n := range numbers() {
		if n > 0 && n%2 == 0 {
			return n // the goroutine is still waiting to send
		}
	}
	return -1
}

func main() {
	fmt.Println("goroutines before:", runtime.NumGoroutine())
	for range 3 {
		fmt.Println(firstEven())
	}
	fmt.Println("goroutines after:", runtime.NumGoroutine())
}

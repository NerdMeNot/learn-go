package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1)
	go func() {
		for {
			// a loop with no function calls, no channel, no sleep
		}
	}()
	time.Sleep(10 * time.Millisecond) // the spinning goroutine gets the only thread
	fmt.Println("main still gets its turn")
}

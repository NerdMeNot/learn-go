package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	fmt.Println(runtime.Version())
	t := time.NewTimer(10 * time.Millisecond)
	time.Sleep(50 * time.Millisecond) // the timer fires while nobody is receiving
	t.Stop()
	t.Reset(time.Second) // start again: one second from now

	start := time.Now()
	<-t.C
	if time.Since(start) < 500*time.Millisecond {
		fmt.Println("received at once: a stale value from the first firing")
	} else {
		fmt.Println("received after about a second: no stale value")
	}
}

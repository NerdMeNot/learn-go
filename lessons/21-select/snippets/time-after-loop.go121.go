package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	msgs := make(chan int)
	go func() {
		for i := 0; i < 1_000_000; i++ {
			msgs <- i
		}
		close(msgs)
	}()

	n := 0
loop:
	for {
		select {
		case _, ok := <-msgs:
			if !ok {
				break loop
			}
			n++
		case <-time.After(time.Minute): // a new one-minute timer on every pass
			fmt.Println("no message for a minute")
			return
		}
	}

	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println(runtime.Version())
	fmt.Println("messages:", n)
	// Rounded to the nearest 50 MiB, so that two runs print the same line.
	fmt.Println("heap in use after GC: about", (m.HeapInuse>>20+25)/50*50, "MiB")
}

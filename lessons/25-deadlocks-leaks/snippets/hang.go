package main

import (
	"fmt"
	"os"
	"runtime/pprof"
	"time"
)

func main() {
	// A heartbeat goroutine that runs for ever, as servers often have.
	go func() {
		for {
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// A watchdog, so this page's run ends: after 2s, show every goroutine and exit.
	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("after 2s, main is still waiting. Every goroutine:")
		pprof.Lookup("goroutine").WriteTo(os.Stdout, 2)
		os.Exit(0)
	}()

	ch := make(chan int)
	<-ch // nobody sends; the runtime does not call this a deadlock
}

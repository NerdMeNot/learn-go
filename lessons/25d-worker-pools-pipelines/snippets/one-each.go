package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// thumbnail pretends to shrink a photo, which takes a moment.
func thumbnail(photo int) {
	time.Sleep(10 * time.Millisecond)
}

func main() {
	var wg sync.WaitGroup
	for photo := range 100 {
		wg.Go(func() { thumbnail(photo) })
	}
	// NumGoroutine counts the goroutines alive now, main included.
	fmt.Println("at work right now:", runtime.NumGoroutine()-1)
	wg.Wait()
}

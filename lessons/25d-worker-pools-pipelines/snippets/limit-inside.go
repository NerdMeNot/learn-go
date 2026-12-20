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
	slots := make(chan struct{}, 3) // room for three
	var wg sync.WaitGroup
	for photo := range 100 {
		wg.Go(func() {
			slots <- struct{}{} // take a slot, or wait for one
			thumbnail(photo)
			<-slots // give it back
		})
	}
	fmt.Println("goroutines started:", runtime.NumGoroutine()-1)
	wg.Wait()
}

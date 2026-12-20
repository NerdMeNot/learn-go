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
	slots := make(chan struct{}, 3)
	var wg sync.WaitGroup
	for photo := range 100 {
		slots <- struct{}{} // the loop itself waits for a slot
		wg.Go(func() {
			thumbnail(photo)
			<-slots
		})
		if photo == 50 {
			fmt.Println("goroutines at photo 50:", runtime.NumGoroutine()-1)
		}
	}
	wg.Wait()
}

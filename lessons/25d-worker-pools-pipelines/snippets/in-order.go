package main

import (
	"fmt"
	"sync"
	"time"
)

// Longer names take longer here, so they finish out of order.
func thumbnail(photo string) string {
	time.Sleep(time.Duration(len(photo)) * time.Millisecond)
	return "small-" + photo
}

func main() {
	photos := []string{"birthday.jpg", "dog.jpg", "beach.jpg", "cake.jpg"}
	small := make([]string, len(photos)) // one space per photo
	slots := make(chan struct{}, 3)
	var wg sync.WaitGroup
	for i, photo := range photos {
		slots <- struct{}{}
		wg.Go(func() {
			small[i] = thumbnail(photo) // my own space, nobody else's
			<-slots
		})
	}
	wg.Wait()
	fmt.Println(small)
}

package main

import (
	"fmt"
	"time"
)

func main() {
	queue := make(chan int, 4) // the producer may get at most 4 ahead
	done := make(chan struct{})
	go func() { // a slow consumer
		defer close(done)
		for range queue {
			time.Sleep(2 * time.Millisecond)
		}
	}()

	ahead := 0
	start := time.Now()
	for i := range 50 {
		queue <- i
		ahead = max(ahead, len(queue))
	}
	close(queue)
	sent := time.Since(start)
	<-done

	fmt.Println("most values waiting in the buffer:", ahead)
	fmt.Println("the producer was slowed to the consumer's pace:", sent > 80*time.Millisecond)
}

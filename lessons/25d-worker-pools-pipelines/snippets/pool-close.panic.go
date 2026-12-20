package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan int)
	results := make(chan string)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			defer close(results) // "I'm done, so I'll close it"
			for photo := range jobs {
				results <- fmt.Sprintf("small-%d.jpg", photo)
			}
		})
	}
	go func() {
		for photo := 1; photo <= 6; photo++ {
			jobs <- photo
		}
	}()

	for range 6 {
		<-results
	}
	fmt.Println("got all 6 thumbnails")
	close(jobs) // no more work, so every worker finishes
	wg.Wait()
}

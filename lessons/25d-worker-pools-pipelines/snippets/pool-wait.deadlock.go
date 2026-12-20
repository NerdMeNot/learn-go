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
		wg.Go(func() { // a worker
			for photo := range jobs {
				results <- fmt.Sprintf("small-%d.jpg", photo)
			}
		})
	}
	go func() { // hands out the work
		for photo := 1; photo <= 6; photo++ {
			jobs <- photo
		}
		close(jobs)
	}()

	wg.Wait() // wait for the workers to finish...
	close(results)
	for small := range results { // ...then collect what they made
		fmt.Println(small)
	}
}

package main

import (
	"fmt"
	"slices"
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
	go func() { // hands out the work, then says there is no more
		for photo := 1; photo <= 6; photo++ {
			jobs <- photo
		}
		close(jobs)
	}()
	go func() { // closes results once every worker has finished
		wg.Wait()
		close(results)
	}()

	var done []string
	for small := range results { // main collects straight away
		done = append(done, small)
	}
	slices.Sort(done) // they arrive in any order
	fmt.Println(done)
}

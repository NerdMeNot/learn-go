package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := []string{"resize", "upload"}
	var wg sync.WaitGroup
	wg.Add(3) // one more than the goroutines started below
	for _, job := range jobs {
		go func() {
			defer wg.Done()
			_ = job // the work would go here
		}()
	}
	fmt.Println("waiting for", len(jobs), "jobs")
	wg.Wait()
	fmt.Println("all done")
}

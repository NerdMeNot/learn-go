package main

import "fmt"

func main() {
	jobs := make(chan int, 100)
	for i := range 100 {
		jobs <- i
	}
	quit := make(chan struct{})
	close(quit) // asked to stop before the first job

	done := 0
	for {
		select { // check quit on its own first: it wins whenever it is ready
		case <-quit:
			fmt.Println("stopped after", done, "jobs")
			return
		default:
		}
		select {
		case <-quit:
			fmt.Println("stopped after", done, "jobs")
			return
		case <-jobs:
			done++
		}
	}
}

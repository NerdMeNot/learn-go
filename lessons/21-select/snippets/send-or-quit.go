package main

import "fmt"

// friend keeps sending updates until done is closed.
func friend(updates chan<- string, done <-chan struct{}, sent chan<- int) {
	n := 0
	for {
		select {
		case updates <- "still on my way": // a send case
			n++
		case <-done:
			sent <- n
			return
		}
	}
}

func main() {
	updates := make(chan string)
	done := make(chan struct{})
	sent := make(chan int)
	go friend(updates, done, sent)

	for range 3 {
		fmt.Println(<-updates)
	}
	close(done) // "you can stop now"
	fmt.Println("friend sent", <-sent, "updates and stopped")
}

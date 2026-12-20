package main

import "fmt"

func main() {
	chat := make(chan string, 2)
	chat <- "leaving now"
	chat <- "two minutes away"
	close(chat)
	cancelled := make(chan bool) // stays quiet in this run

	for round := 1; round <= 5; round++ { // at most 5, so this run ends
		select {
		case msg, ok := <-chat:
			if ok {
				fmt.Println("round", round, msg)
				continue
			}
			fmt.Println("round", round, "chat closed, break")
			break
		case <-cancelled:
			return
		}
	}
	fmt.Println("out of the loop")
}

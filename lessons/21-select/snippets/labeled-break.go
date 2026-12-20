package main

import "fmt"

func main() {
	chat := make(chan string, 2)
	chat <- "leaving now"
	chat <- "two minutes away"
	close(chat)
	cancelled := make(chan bool)

	round := 0
loop: // a name for the for loop
	for {
		round++
		select {
		case msg, ok := <-chat:
			if !ok {
				fmt.Println("round", round, "chat closed, break")
				break loop // leave the loop with that name
			}
			fmt.Println("round", round, msg)
		case <-cancelled:
			return
		}
	}
	fmt.Println("out of the loop")
}

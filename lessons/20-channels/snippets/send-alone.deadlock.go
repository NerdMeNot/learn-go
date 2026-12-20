package main

import "fmt"

func main() {
	cups := make(chan string)
	cups <- "latte"     // waits here for someone to take it
	fmt.Println(<-cups) // the only taker is one line too late
}

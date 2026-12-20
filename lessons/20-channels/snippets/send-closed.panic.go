package main

import "fmt"

func main() {
	logs := make(chan string, 10)
	logs <- "started"
	close(logs)
	fmt.Println("closed; one value still buffered:", len(logs))
	logs <- "late message"
	fmt.Println("not reached")
}

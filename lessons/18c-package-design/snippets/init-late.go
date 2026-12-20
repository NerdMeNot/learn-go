package main

import "fmt"

var seats int

func init() {
	seats = 4 // set up the number of seats first... or so it looks
}

var chairs = make([]string, seats) // one chair for each seat

func main() {
	fmt.Println("seats:", seats, "chairs:", len(chairs))
}

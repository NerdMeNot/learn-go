package main

import "fmt"

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
)

func plan(day Weekday) {
	fmt.Println("planning day", day)
}

func main() {
	plan(Monday)

	tickets := 42
	plan(tickets)
}

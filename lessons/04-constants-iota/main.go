package main

import "fmt"

const greeting = "hello"
const maxRetries = 3

// Weekday is a type of its own, with one constant per day.
type Weekday int

const (
	Sunday  Weekday = iota // iota is 0 on the first line of the block
	Monday                 // 1: the line above repeats, with iota one higher
	Tuesday                // 2
)

const (
	_  = iota             // skip 0
	KB = 1 << (10 * iota) // 1 << 10
	MB                    // 1 << 20
	GB                    // 1 << 30
)

func main() {
	fmt.Println(greeting, "- retries:", maxRetries)
	fmt.Println("Sunday:", Sunday, "Tuesday:", Tuesday)
	fmt.Println("KB:", KB, "MB:", MB, "GB:", GB)
}

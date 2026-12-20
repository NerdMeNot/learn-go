package main

import (
	"fmt"
	"time"
)

func main() {
	focus := 25 * time.Minute
	fmt.Println(focus)
	fmt.Println(4*focus + 30*time.Minute)
	fmt.Println(focus.Seconds(), "seconds")
	fmt.Println(time.Duration(25)) // no unit: what is it?
}

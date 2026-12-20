package main

import (
	"fmt"
	"time"
)

func toaster() {
	defer fmt.Println("toaster: off") // never runs
	fmt.Println("toaster: on")
	time.Sleep(time.Hour) // still busy when main returns
}

func main() {
	go toaster()
	time.Sleep(100 * time.Millisecond) // long enough for it to switch on
	fmt.Println("breakfast!")
}

package main

import "fmt"

func brew() string {
	return "latte"
}

func main() {
	cup := go brew() // can a goroutine hand its result straight back?
	fmt.Println("got a", cup)
}

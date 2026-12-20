package main

import (
	"fmt"
	"time"
)

func prepare(item string, takes time.Duration) {
	time.Sleep(takes)
	fmt.Println(item, "is ready")
}

func main() {
	go prepare("kettle", 300*time.Millisecond)
	go prepare("toast", 100*time.Millisecond)
	time.Sleep(200 * time.Millisecond) // surely that's enough?
	fmt.Println("breakfast!")
}

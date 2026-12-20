package main

import (
	"fmt"
	"time"
)

func prepare(item string, takes time.Duration) {
	time.Sleep(takes) // pause here: stands in for the real work
	fmt.Println(item, "is ready")
}

func main() {
	prepare("kettle", 300*time.Millisecond)
	prepare("toast", 100*time.Millisecond)
	fmt.Println("breakfast!")
}

package main

import (
	"fmt"
	"sync"
	"time"
)

func prepare(item string, takes time.Duration, wg *sync.WaitGroup) {
	defer wg.Done() // when this function ends: one fewer to wait for
	time.Sleep(takes)
	fmt.Println(item, "is ready")
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2) // two things to wait for
	go prepare("kettle", 300*time.Millisecond, &wg)
	go prepare("toast", 100*time.Millisecond, &wg)
	wg.Wait() // stop here until the count is back to zero
	fmt.Println("breakfast!")
}

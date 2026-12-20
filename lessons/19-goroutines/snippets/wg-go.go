package main

import (
	"fmt"
	"sync"
	"time"
)

func prepare(item string, takes time.Duration) {
	time.Sleep(takes)
	fmt.Println(item, "is ready")
}

func main() {
	var wg sync.WaitGroup
	wg.Go(func() { prepare("kettle", 300*time.Millisecond) })
	wg.Go(func() { prepare("toast", 100*time.Millisecond) })
	wg.Wait()
	fmt.Println("breakfast!")
}

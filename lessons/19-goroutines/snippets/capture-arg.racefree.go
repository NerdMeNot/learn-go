package main

import (
	"fmt"
	"sync"
)

func report(status string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("goroutine sees:", status)
}

func main() {
	var wg sync.WaitGroup
	status := "starting"
	wg.Add(1)
	go report(status, &wg) // the argument is evaluated now: report gets its own copy
	status = "running"
	wg.Wait()
	fmt.Println("main has:", status)
}

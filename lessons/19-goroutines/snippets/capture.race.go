package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	status := "starting"
	wg.Go(func() {
		fmt.Println("goroutine sees:", status) // reads main's variable, not a copy
	})
	status = "running" // main writes the same variable
	wg.Wait()
}

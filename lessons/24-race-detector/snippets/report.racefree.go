package main

import (
	"fmt"
	"sync"
)

var balance int

func deposit(amount int) {
	balance = balance + amount
}

func main() {
	var wg sync.WaitGroup
	wg.Go(func() { deposit(100) }) // Add(1), go, Done(), in one call
	wg.Wait()                      // everything the goroutine did happens before this returns
	fmt.Println("balance:", balance)
}

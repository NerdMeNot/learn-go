package main

import (
	"fmt"
	"sync"
)

type Order struct {
	ID    int
	Total int
}

func main() {
	orders := make(chan *Order, 1)
	var wg sync.WaitGroup
	wg.Go(func() {
		o := <-orders
		fmt.Println("order", o.ID, "total", o.Total)
	})

	o := &Order{ID: 1, Total: 250}
	orders <- o // sends the pointer: both goroutines now share one Order
	o.Total = 0 // reset it for the next order
	wg.Wait()
}

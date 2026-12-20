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
	orders := make(chan Order, 1) // a channel of values, not pointers
	var wg sync.WaitGroup
	wg.Go(func() {
		o := <-orders
		fmt.Println("order", o.ID, "total", o.Total)
	})

	o := Order{ID: 1, Total: 250}
	orders <- o // sends a copy
	o.Total = 0 // changes main's copy only
	wg.Wait()
	fmt.Println("main's copy:", o.Total)
}

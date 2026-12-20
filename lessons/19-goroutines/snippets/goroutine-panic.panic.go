package main

import (
	"fmt"
	"sync"
)

func main() {
	defer func() {
		if r := recover(); r != nil { // main's recover: it never sees the panic below
			fmt.Println("recovered:", r)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		var ids []int
		fmt.Println("first id:", ids[0]) // index out of range, in this goroutine
	}()
	wg.Wait()
	fmt.Println("not reached")
}

package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var port atomic.Value
	port.Store(8080)
	fmt.Println("port:", port.Load().(int))
	port.Store("8080") // a string this time
	fmt.Println("never printed")
}

package main

import (
	"fmt"
	"sync"
)

var (
	mu    sync.Mutex
	queue = []string{"a", "b"}
)

func pop() string {
	mu.Lock()
	defer mu.Unlock()
	item := queue[0]
	queue = queue[1:]
	mu.Unlock() // "release early": now the deferred Unlock is one too many
	return item
}

func main() {
	defer func() {
		fmt.Println("recovered:", recover()) // never runs: this is not a panic
	}()
	fmt.Println(pop())
}

package main

import (
	"fmt"
	"sync"
	"time"
)

func process(job string, wg *sync.WaitGroup) {
	defer wg.Done()
	if job == "" {
		fmt.Println("skipping an empty job")
		wg.Done() // a second Done: the deferred one above runs too
		return
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go process("", &wg)
	time.Sleep(50 * time.Millisecond) // main does other work before it waits
	wg.Wait()
	fmt.Println("not reached")
}

package main

import (
	"fmt"
	"os"
	"sync"
)

var hits int

func record(wg *sync.WaitGroup) {
	defer wg.Done()
	hits++
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go record(&wg)
	// The racy path runs only when the program is given an argument.
	if len(os.Args) > 1 {
		hits++ // a race with record: no lock, no ordering
	}
	wg.Wait()
	fmt.Println("hits:", hits)
}

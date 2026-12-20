package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	files := []string{"a.txt", "b.txt"}
	sizes := make([]int, len(files))
	wg.Add(3) // one more than the goroutines started
	for i, f := range files {
		go func() {
			defer wg.Done()
			sizes[i] = len(f)
		}()
	}
	fmt.Println("waiting for the workers")
	wg.Wait() // waits for a third Done that never comes
	fmt.Println("sizes:", sizes)
}

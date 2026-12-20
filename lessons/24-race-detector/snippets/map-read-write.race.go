package main

import (
	"fmt"
	"sync"
)

func main() {
	hits := map[string]int{}
	var wg sync.WaitGroup
	wg.Go(func() {
		hits["home"]++ // one write
	})
	fmt.Println("home:", hits["home"]) // one read, at about the same time
	wg.Wait()
}

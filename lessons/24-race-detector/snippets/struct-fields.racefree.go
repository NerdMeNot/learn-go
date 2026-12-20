package main

import (
	"fmt"
	"sync"
)

type Stats struct {
	Reads  int
	Writes int
}

func main() {
	var s Stats
	var wg sync.WaitGroup
	// Two goroutines, two different fields: two different variables, no race.
	wg.Go(func() {
		for range 1000 {
			s.Reads++
		}
	})
	wg.Go(func() {
		for range 1000 {
			s.Writes++
		}
	})
	wg.Wait()
	fmt.Printf("%+v\n", s)
}

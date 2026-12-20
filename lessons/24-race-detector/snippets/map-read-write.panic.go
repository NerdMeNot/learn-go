package main

import "fmt"

func main() {
	hits := map[string]int{}
	go func() {
		for i := 0; ; i++ {
			hits["home"] = i // writes, forever
		}
	}()
	total := 0
	for range 100_000_000 { // long enough for the two to collide
		total += hits["home"] // reads, at the same time
	}
	fmt.Println("total:", total)
}

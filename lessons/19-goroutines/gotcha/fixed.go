package main

import (
	"fmt"
	"sync"
	"time"
)

// saveReport stands in for slow work: writing a file, sending an email.
func saveReport(total int) {
	time.Sleep(50 * time.Millisecond)
	fmt.Println("saved report: total", total)
}

func main() {
	total := 0
	for _, n := range []int{3, 4, 5} {
		total += n
	}
	var wg sync.WaitGroup
	wg.Go(func() { saveReport(total) }) // save in the background
	fmt.Println("total:", total)
	wg.Wait() // main returns only after the save has finished
}

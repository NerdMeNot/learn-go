package main

import (
	"fmt"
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
	go saveReport(total) // save in the background
	fmt.Println("total:", total)
}

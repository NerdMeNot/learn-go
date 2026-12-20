// where reads a goroutine dump (what a Go program prints on Ctrl-\) and says where the
// program's own goroutines were: what each was waiting on, and at which line.
//
//	go run ./where goroutines.txt
package main

import (
	"fmt"
	"os"

	"example.com/crawl/stats"
)

func main() {
	dump, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, l := range stats.Summarize(string(dump)) {
		fmt.Println(l)
	}
}

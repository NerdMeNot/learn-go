// A pretend crawler: fetching a page is sleeping a moment, so the demo needs no network.
package main

import (
	"fmt"
	"time"
)

const pages = 3000

func fetch(n int) {
	time.Sleep(time.Millisecond)
}

func main() {
	for i := 1; i <= pages; i++ {
		fetch(i)
	}
	fmt.Println("fetched", pages, "pages")
}

// A task that submits more work to its own pool and waits for it.
package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/panjf2000/ants/v2"
)

// page "fetches" a page, then fetches its image through the same pool.
func page(pool *ants.Pool, done chan<- string) func() {
	return func() {
		var image sync.WaitGroup
		image.Add(1)
		err := pool.Submit(func() {
			defer image.Done()
		})
		if err != nil {
			done <- "image: " + err.Error()
			return
		}
		image.Wait()
		done <- "page and image fetched"
	}
}

func try(title string, options ...ants.Option) {
	fmt.Println(title)
	pool, err := ants.NewPool(1, options...)
	if err != nil {
		panic(err)
	}
	defer pool.Release()

	done := make(chan string, 1)
	if err := pool.Submit(page(pool, done)); err != nil {
		fmt.Println("submit:", err)
		return
	}
	select {
	case msg := <-done:
		fmt.Println(msg)
	case <-time.After(time.Second):
		fmt.Println("nothing after 1s; running =", pool.Running(), "waiting =", pool.Waiting())
	}
}

func main() {
	try("a pool of one:")
	fmt.Println()
	try("a pool of one with WithNonblocking(true):", ants.WithNonblocking(true))
}

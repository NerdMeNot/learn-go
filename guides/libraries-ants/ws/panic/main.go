// A task that panics, in a pool. Does the program crash? Does Wait come back?
package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/panjf2000/ants/v2"
)

func resize(name string) {
	header := []byte{}
	if name != "corrupt.jpg" {
		header = []byte("JPEG")
	}
	fmt.Println("resizing", name, "- header", string(header[:4]))
}

func main() {
	pool, err := ants.NewPool(2)
	if err != nil {
		panic(err)
	}
	defer pool.Release()

	var wg sync.WaitGroup
	for _, name := range []string{"a.jpg", "corrupt.jpg", "c.jpg"} {
		wg.Add(1)
		err := pool.Submit(func() {
			resize(name)
			wg.Done()
		})
		if err != nil {
			wg.Done()
			fmt.Println("submit:", err)
		}
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("all done")
	case <-time.After(2 * time.Second):
		fmt.Println("still waiting after 2s; workers running:", pool.Running())
	}
}

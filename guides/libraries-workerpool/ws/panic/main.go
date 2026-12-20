// A task that panics, in a pool. Does the program survive? Run it as it is, then with SAFE=1.
package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/gammazero/workerpool"
)

func resize(name string) {
	header := []byte{}
	if name != "corrupt.jpg" {
		header = []byte("JPEG")
	}
	fmt.Println("resizing", name, "- header", string(header[:4]))
}

// safely wraps a task so that a panic inside it ends only that task.
func safely(task func()) func() {
	return func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("recovered:", r)
			}
		}()
		task()
	}
}

func main() {
	pool := workerpool.New(2)

	var wg sync.WaitGroup
	for _, name := range []string{"a.jpg", "corrupt.jpg", "c.jpg"} {
		task := func() {
			defer wg.Done()
			resize(name)
		}
		if os.Getenv("SAFE") == "1" {
			task = safely(task)
		}

		wg.Add(1)
		if err := pool.Do(task); err != nil {
			wg.Done()
			fmt.Println("do:", err)
		}
	}
	wg.Wait()
	pool.StopWait()
	fmt.Println("all done")
}

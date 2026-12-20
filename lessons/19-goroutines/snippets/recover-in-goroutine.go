package main

import (
	"fmt"
	"sync"
)

// safely runs f and turns a panic inside it into an error.
// It must run in the same goroutine as f.
func safely(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	f()
	return nil
}

func main() {
	tasks := []func(){
		func() { fmt.Println("task 0 runs") },
		func() { panic("task 1 failed") },
	}
	errs := make([]error, len(tasks))
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Go(func() { errs[i] = safely(task) })
	}
	wg.Wait()
	for i, err := range errs {
		fmt.Printf("task %d: %v\n", i, err)
	}
}

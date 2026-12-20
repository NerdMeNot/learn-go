// A pool with a queue of two and non-blocking submission, fed six tasks fire-and-forget.
package main

import (
	"fmt"
	"sync"

	"github.com/alitto/pond/v2"
)

func main() {
	pool := pond.NewPool(1, pond.WithQueueSize(2), pond.WithNonBlocking(true))
	gate := make(chan struct{})

	var mu sync.Mutex
	var ran []int

	var tasks []pond.Task
	for i := range 6 {
		tasks = append(tasks, pool.Submit(func() {
			if i == 0 {
				<-gate
			}
			mu.Lock()
			ran = append(ran, i)
			mu.Unlock()
		}))
	}

	close(gate)
	pool.StopAndWait()

	fmt.Println("tasks that ran:", ran)
	fmt.Println("submitted:", pool.SubmittedTasks(), "dropped:", pool.DroppedTasks())
	fmt.Println("task 5 says:", tasks[5].Wait())
}

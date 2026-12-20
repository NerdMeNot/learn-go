package runall

import (
	"fmt"
	"sync"
)

// RunAll runs every task in its own goroutine and waits for all of them.
// A task that panics must not crash the program: its panic becomes an error,
// errs[i], that mentions the panic's value. A task that returns normally gets
// a nil error. errs has one entry per task, in the order of tasks.
func RunAll(tasks []func()) (errs []error) {
	errs = make([]error, len(tasks))
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("task %d panicked: %v", i, r)
				}
			}()
			task()
		}()
	}
	wg.Wait()
	return errs
}

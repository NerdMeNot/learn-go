// Eight workers try to claim the same job. Every call on the set is safe, but is the sequence?
package main

import (
	"fmt"
	"sync"
	"time"

	mapset "github.com/deckarep/golang-set/v3"
)

// run starts eight workers at once and counts how many believe they claimed the job.
func run(claim func(claimed mapset.Set[string], job string) bool) int {
	claimed := mapset.NewSet[string]()
	var wg sync.WaitGroup
	var mu sync.Mutex
	winners := 0
	start := make(chan struct{})
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if claim(claimed, "job-7") {
				mu.Lock()
				winners++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	return winners
}

func main() {
	checkThenAdd := func(claimed mapset.Set[string], job string) bool {
		if claimed.Contains(job) {
			return false
		}
		time.Sleep(time.Millisecond) // the work between looking and writing
		claimed.Add(job)
		return true
	}
	justAdd := func(claimed mapset.Set[string], job string) bool {
		return claimed.Add(job)
	}

	fmt.Println("Contains, then Add:", run(checkThenAdd), "workers think they own job-7")
	fmt.Println("if Add(...):       ", run(justAdd), "worker thinks it owns job-7")
}

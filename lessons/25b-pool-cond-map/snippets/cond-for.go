package main

import (
	"fmt"
	"slices"
	"sync"
)

type Queue struct {
	mu       sync.Mutex
	nonEmpty *sync.Cond
	items    []string
	waiting  int
}

func (q *Queue) Get() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 { // woken, but the item may be gone: look again
		q.waiting++
		q.nonEmpty.Wait()
		q.waiting--
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item
}

func (q *Queue) Put(item string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
	q.nonEmpty.Broadcast()
}

func main() {
	q := &Queue{}
	q.nonEmpty = sync.NewCond(&q.mu)
	got := make(chan string)
	for range 2 {
		go func() { got <- q.Get() }()
	}
	for { // wait until both consumers are inside Wait
		q.mu.Lock()
		if q.waiting == 2 {
			q.mu.Unlock()
			break
		}
		q.mu.Unlock()
	}
	q.Put("job 1")
	first := <-got
	q.mu.Lock()
	fmt.Println("after one item, consumers still waiting:", q.waiting)
	q.mu.Unlock()
	q.Put("job 2")
	results := []string{first, <-got}
	slices.Sort(results) // which consumer got which job changes from run to run
	fmt.Println("got:", results)
}

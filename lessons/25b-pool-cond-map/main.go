package main

import (
	"fmt"
	"sync"
)

// Queue is a bounded queue: Put waits while it is full, Get waits while it is empty.
type Queue struct {
	mu       sync.Mutex
	notFull  *sync.Cond // signalled when an item is taken out
	notEmpty *sync.Cond // signalled when an item is put in
	items    []int
	limit    int
}

func NewQueue(limit int) *Queue {
	q := &Queue{limit: limit}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Put(item int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == q.limit { // a loop, not an if: check again after every wake-up
		q.notFull.Wait()
	}
	q.items = append(q.items, item)
	q.notEmpty.Signal()
}

func (q *Queue) Get() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		q.notEmpty.Wait()
	}
	item := q.items[0]
	q.items = q.items[1:]
	q.notFull.Signal()
	return item
}

func main() {
	q := NewQueue(2) // room for two items
	var wg sync.WaitGroup
	for p := range 2 { // two producers, 50 items each
		wg.Go(func() {
			for i := range 50 {
				q.Put(p*100 + i)
			}
		})
	}
	sums := make([]int, 2) // one per consumer: each writes only its own
	for c := range 2 {     // two consumers, 50 items each
		wg.Go(func() {
			for range 50 {
				sums[c] += q.Get()
			}
		})
	}
	wg.Wait()
	fmt.Println("total of the 100 items:", sums[0]+sums[1])
	fmt.Println("left in the queue:", len(q.items))
}

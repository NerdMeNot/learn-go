package main

import (
	"fmt"
	"sync"
)

type Queue struct {
	mu       sync.Mutex
	nonEmpty *sync.Cond
	items    []string
	waiting  int // how many Gets are waiting: lets main start at the right moment
}

func (q *Queue) Get() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 { // if, where a for belongs
		q.waiting++
		q.nonEmpty.Wait()
		q.waiting--
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item
}

func main() {
	q := &Queue{}
	q.nonEmpty = sync.NewCond(&q.mu)
	done := make(chan bool)
	for range 2 { // two consumers
		go func() {
			fmt.Println("got", q.Get())
			done <- true
		}()
	}
	for { // wait until both consumers are inside Wait
		q.mu.Lock()
		if q.waiting == 2 {
			break
		}
		q.mu.Unlock()
	}
	q.items = append(q.items, "job 1") // one item...
	q.nonEmpty.Broadcast()             // ...and both consumers woken
	q.mu.Unlock()
	<-done
	<-done
}

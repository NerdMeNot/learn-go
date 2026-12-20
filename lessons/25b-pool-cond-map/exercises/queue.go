package queue

import "sync"

// Queue holds at most limit items. Put waits while it is full; Get waits while it is empty.
type Queue struct {
	mu       sync.Mutex
	notFull  *sync.Cond
	notEmpty *sync.Cond
	items    []int
	limit    int
}

func New(limit int) *Queue {
	q := &Queue{limit: limit}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Put(item int) {
	panic("TODO: lock; Wait on notFull in a for loop; append; Signal notEmpty")
}

func (q *Queue) Get() int {
	panic("TODO: lock; Wait on notEmpty in a for loop; take the first item; Signal notFull")
}

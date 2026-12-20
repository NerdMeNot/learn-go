package main

import (
	"cmp"
	"fmt"

	"github.com/emirpasic/gods/queues/priorityqueue"
	"github.com/emirpasic/gods/utils"
	pq2 "github.com/emirpasic/gods/v2/queues/priorityqueue"
)

type job struct {
	priority int
	id       int
}

func byPriority(a, b interface{}) int {
	return utils.IntComparator(a.(job).priority, b.(job).priority)
}

func byPriorityThenID(a, b interface{}) int {
	if c := byPriority(a, b); c != 0 {
		return c
	}
	return utils.IntComparator(a.(job).id, b.(job).id)
}

func drain(name string, q *priorityqueue.Queue) {
	for id := 1; id <= 6; id++ {
		q.Enqueue(job{priority: 1, id: id})
	}
	fmt.Printf("%-24s", name)
	for !q.Empty() {
		next, _ := q.Dequeue()
		fmt.Print(" ", next.(job).id)
	}
	fmt.Println()
}

func main() {
	drain("v1, priority only:", priorityqueue.NewWith(byPriority))
	drain("v1, priority then id:", priorityqueue.NewWith(byPriorityThenID))

	q := pq2.NewWith(func(a, b job) int { return cmp.Compare(a.priority, b.priority) })
	for id := 1; id <= 6; id++ {
		q.Enqueue(job{priority: 1, id: id})
	}
	fmt.Printf("%-24s", "v2 alpha, priority only:")
	for !q.Empty() {
		next, _ := q.Dequeue()
		fmt.Print(" ", next.id)
	}
	fmt.Println()
}

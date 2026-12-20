package main

import (
	"fmt"
	"sync/atomic"
)

type Stats struct {
	Requests atomic.Int64
	Errors   atomic.Int64
}

func report(s Stats) {
	fmt.Println("requests:", s.Requests.Load(), "errors:", s.Errors.Load())
}

func main() {
	var s Stats
	s.Requests.Add(3)
	snapshot := s // copies both counters, as plain memory
	report(snapshot)
}

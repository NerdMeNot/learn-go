package main

import (
	"fmt"
	"sync"
)

type Museum struct {
	mu       sync.Mutex
	visitors int
}

func (m *Museum) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.visitors
}

func (m *Museum) Report() {
	m.mu.Lock()
	defer m.mu.Unlock()
	fmt.Println("writing the report...")
	fmt.Println("visitors:", m.Count()) // Count wants the lock we're holding
}

func main() {
	var m Museum
	m.Report()
}

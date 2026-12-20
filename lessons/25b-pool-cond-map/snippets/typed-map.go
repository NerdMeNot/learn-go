package main

import (
	"fmt"
	"sync"
)

// Map is a sync.Map with types: the assertions live in one place.
type Map[K comparable, V any] struct {
	m sync.Map
}

func (m *Map[K, V]) Load(k K) (V, bool) {
	v, ok := m.m.Load(k)
	if !ok {
		var zero V
		return zero, false
	}
	return v.(V), true
}

func (m *Map[K, V]) Store(k K, v V) { m.m.Store(k, v) }

func (m *Map[K, V]) All(yield func(K, V) bool) { // a range-over-func iterator
	m.m.Range(func(k, v any) bool { return yield(k.(K), v.(V)) })
}

func main() {
	var prices Map[string, int]
	prices.Store("apple", 3)
	prices.Store("pear", 5)
	p, ok := prices.Load("apple")
	fmt.Println("apple:", p, ok)
	_, ok = prices.Load("plum")
	fmt.Println("plum found:", ok)
	total := 0
	for _, v := range prices.All {
		total += v
	}
	fmt.Println("total:", total)
}

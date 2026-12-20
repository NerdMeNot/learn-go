package main

import "fmt"

// Key is comparable: Go allows == on it, and it satisfies comparable.
// It is not strictly comparable: Extra is an interface, and what it holds
// may have no ==.
type Key struct {
	Name  string
	Extra any
}

func Count[K comparable](keys []K) map[K]int {
	m := map[K]int{}
	for _, k := range keys {
		m[k]++
	}
	return m
}

func main() {
	fmt.Println(Count([]Key{{"a", 1}, {"a", 1}, {"b", "x"}}))
	fmt.Println(Count([]Key{{"c", []string{"x"}}}))
}

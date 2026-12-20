package main

import (
	"encoding/json"
	"fmt"
)

// Unique keeps the first of each value, in order.
func Unique[T comparable](xs []T) []T {
	seen := map[T]bool{}
	var out []T
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func main() {
	var tags []any
	if err := json.Unmarshal([]byte(`["go", "web", "go", ["a", "b"]]`), &tags); err != nil {
		fmt.Println("bad JSON:", err)
		return
	}
	fmt.Println("tags:", len(tags))
	fmt.Println("unique:", Unique(tags))
}

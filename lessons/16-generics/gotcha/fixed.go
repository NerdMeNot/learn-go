package main

import (
	"encoding/json"
	"fmt"
)

// UniqueBy keeps the first value for each key. The values can be of any type;
// only the key has to be comparable.
func UniqueBy[T any, K comparable](xs []T, key func(T) K) []T {
	seen := map[K]bool{}
	var out []T
	for _, x := range xs {
		k := key(x)
		if !seen[k] {
			seen[k] = true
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
	// Key each value by its type and its printed form: a string, never a slice.
	byText := func(v any) string { return fmt.Sprintf("%T %v", v, v) }
	fmt.Println("unique:", UniqueBy(tags, byText))
}

package main

import "fmt"

type List[T any] struct {
	items []T
}

// Map is a method with its own type parameter, U. Go 1.27 allows this.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := List[U]{}
	for _, x := range l.items {
		out.items = append(out.items, f(x))
	}
	return out
}

func main() {
	words := List[string]{items: []string{"go", "rust", "c"}}
	lengths := words.Map(func(s string) int { return len(s) })
	fmt.Println("lengths:", lengths.items)
}

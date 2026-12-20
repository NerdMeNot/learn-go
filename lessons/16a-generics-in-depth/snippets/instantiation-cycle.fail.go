package main

import "fmt"

type List[T any] []T

// Chunk returns a List of Lists: List[T] mentions List[List[T]], which
// would need List[List[List[T]]], and so on without end.
func (l List[T]) Chunk(n int) List[List[T]] {
	var out List[List[T]]
	for i := 0; i < len(l); i += n {
		out = append(out, l[i:min(i+n, len(l))])
	}
	return out
}

func main() {
	fmt.Println(List[int]{1, 2, 3, 4, 5}.Chunk(2))
}

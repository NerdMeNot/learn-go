package main

import "fmt"

type List[T any] []T

// As a package function, Chunk is instantiated only for the T it is called
// with, and nothing asks for List[List[List[T]]].
func Chunk[T any](l List[T], n int) List[List[T]] {
	var out List[List[T]]
	for i := 0; i < len(l); i += n {
		out = append(out, l[i:min(i+n, len(l))])
	}
	return out
}

func main() {
	fmt.Println(Chunk(List[int]{1, 2, 3, 4, 5}, 2))
}

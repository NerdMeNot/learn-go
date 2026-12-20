package main

import "fmt"

type List[T any] []T

func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

func main() {
	l := List[int]{1, 2}
	toAny := l.Map // which U?
	fmt.Println(toAny)
}

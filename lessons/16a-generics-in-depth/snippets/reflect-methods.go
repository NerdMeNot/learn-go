package main

import (
	"fmt"
	"reflect"
)

type List[T any] []T

func (l List[T]) Len() int { return len(l) }

func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

func main() {
	t := reflect.TypeOf(List[int]{})
	fmt.Println("methods reflect sees:", t.NumMethod())
	for i := range t.NumMethod() {
		fmt.Println(" ", t.Method(i).Name)
	}
	_, ok := t.MethodByName("Map")
	fmt.Println("MethodByName(\"Map\") found:", ok)

	// An interface check sees only the methods without type parameters.
	_, isLener := any(List[int]{}).(interface{ Len() int })
	fmt.Println("List[int] has Len() int:", isLener)
}

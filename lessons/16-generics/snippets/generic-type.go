package main

import "fmt"

// Pair is a generic type with two type parameters.
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("%v=%v", p.Key, p.Value) }

func main() {
	p := Pair[string, int]{"port", 8080}
	q := Pair[string, bool]{Key: "debug"}
	fmt.Println(p, q)

	// Each instantiation is its own type, and the program knows which at run time.
	fmt.Printf("p: %T\nq: %T\n", p, q)
	var x any = p
	_, isPairStringInt := x.(Pair[string, int])
	_, isPairStringBool := x.(Pair[string, bool])
	fmt.Println("is Pair[string, int]:", isPairStringInt)
	fmt.Println("is Pair[string, bool]:", isPairStringBool)
}

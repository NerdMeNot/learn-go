package main

type Set[T comparable] = map[T]struct{}

// An alias names an existing type; methods belong to a defined type.
func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

func main() {}

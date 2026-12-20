package generic

// Set holds distinct values of any comparable type.
// The zero value is not ready to use; make one with NewSet.
type Set[T comparable] struct {
	m map[T]struct{}
}

// NewSet returns a set holding the given values.
func NewSet[T comparable](values ...T) *Set[T] {
	s := &Set[T]{m: map[T]struct{}{}}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

// Add puts v in the set. Adding a value twice keeps one copy.
func (s *Set[T]) Add(v T) {
	s.m[v] = struct{}{}
}

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Len is the number of distinct values.
func (s *Set[T]) Len() int {
	return len(s.m)
}

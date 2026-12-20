package generic

// List is a slice with chainable methods.
type List[T any] []T

// Filter returns the items for which keep returns true, in order.
func (l List[T]) Filter(keep func(T) bool) List[T] {
	panic("TODO: start from List[T]{}, append each x where keep(x)")
}

// Map returns f applied to each item, in order. U is Map's own type parameter.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	panic("TODO: make(List[U], 0, len(l)), then append f(x) for each x")
}

// Fold combines the items from left to right, starting from init.
// An empty list gives init.
func (l List[T]) Fold[A any](init A, f func(A, T) A) A {
	panic("TODO: acc := init; acc = f(acc, x) for each x; return acc")
}

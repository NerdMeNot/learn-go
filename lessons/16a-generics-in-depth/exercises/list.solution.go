package generic

// List is a slice with chainable methods.
type List[T any] []T

// Filter returns the items for which keep returns true, in order.
func (l List[T]) Filter(keep func(T) bool) List[T] {
	out := List[T]{}
	for _, x := range l {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Map returns f applied to each item, in order. U is Map's own type parameter.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], 0, len(l))
	for _, x := range l {
		out = append(out, f(x))
	}
	return out
}

// Fold combines the items from left to right, starting from init.
// An empty list gives init.
func (l List[T]) Fold[A any](init A, f func(A, T) A) A {
	acc := init
	for _, x := range l {
		acc = f(acc, x)
	}
	return acc
}

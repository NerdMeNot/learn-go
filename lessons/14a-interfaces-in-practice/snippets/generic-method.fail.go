package main

import "io"

// Discard's Write has a type parameter of its own, T (new in Go 1.27).
type Discard struct{}

func (Discard) Write[T any](p []T) (int, error) { return len(p), nil }

var _ io.Writer = Discard{}

func main() {}

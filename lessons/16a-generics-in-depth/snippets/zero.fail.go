package main

// nil and 0 are not values of every type, so neither is a T.
func Reset[T any](p *T) {
	*p = nil
}

func Empty[T any]() T {
	return 0
}

func main() {}

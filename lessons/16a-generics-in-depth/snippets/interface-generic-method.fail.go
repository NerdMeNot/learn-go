package main

// An interface may not list a method with type parameters.
type Mapper interface {
	Map[U any](f func(int) U) []U
}

func main() {}

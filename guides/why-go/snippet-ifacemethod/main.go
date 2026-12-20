package main

import "fmt"

// Interface methods still cannot have type parameters of their own.
type Mapper interface {
	Map[U any](f func(int) U) []U
}

func main() {
	var m Mapper
	fmt.Println(m == nil)
}

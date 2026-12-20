package main

import "fmt"

// Converter has an ordinary method. A generic method cannot implement it.
type Converter interface {
	Convert(x int) string
}

type Fmt struct{}

func (Fmt) Convert[T any](x T) string { return fmt.Sprint(x) }

func main() {
	var c Converter = Fmt{}
	fmt.Println(c.Convert(42))
}

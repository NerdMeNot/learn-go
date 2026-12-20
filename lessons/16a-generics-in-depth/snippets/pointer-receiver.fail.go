package main

import (
	"fmt"
	"strconv"
)

type Setter interface {
	Set(s string) error
}

type Celsius float64

func (c *Celsius) Set(s string) error {
	v, err := strconv.ParseFloat(s, 64)
	*c = Celsius(v)
	return err
}

func ParseAll[T Setter](xs []string) []T { return make([]T, len(xs)) }

// Taking the address does not help: *T is a pointer to a type parameter,
// and it has no methods of its own.
func ParseAny[T any](xs []string) []T {
	out := make([]T, len(xs))
	for i, s := range xs {
		(&out[i]).Set(s)
	}
	return out
}

func main() {
	fmt.Println(ParseAll[Celsius]([]string{"21.5"}))
}

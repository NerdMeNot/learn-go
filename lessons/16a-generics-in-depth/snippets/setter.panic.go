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

// ParseAll makes one T for each string and lets it read itself.
func ParseAll[T Setter](xs []string) []T {
	out := make([]T, len(xs))
	for i, s := range xs {
		out[i].Set(s)
	}
	return out
}

func main() {
	fmt.Println(ParseAll[*Celsius]([]string{"21.5", "19"}))
}

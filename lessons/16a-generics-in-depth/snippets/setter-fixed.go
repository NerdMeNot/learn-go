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

// T is the value we store. PT is "a pointer to T that has Set".
func ParseAll[T any, PT interface {
	*T
	Set(string) error
}](xs []string) []T {
	out := make([]T, len(xs))
	for i, s := range xs {
		PT(&out[i]).Set(s)
	}
	return out
}

func main() {
	fmt.Println(ParseAll[Celsius]([]string{"21.5", "19"}))
}

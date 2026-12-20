package main

import (
	"fmt"
	"strings"
)

type Path []string

func (p Path) String() string { return "/" + strings.Join(p, "/") }

// Upper takes []E and returns []E: a Path goes in, a plain []string comes out.
func Upper[E ~string](xs []E) []E {
	out := make([]E, len(xs))
	for i, x := range xs {
		out[i] = E(strings.ToUpper(string(x)))
	}
	return out
}

func main() {
	p := Path{"usr", "local"}
	fmt.Println(Upper(p).String())
}

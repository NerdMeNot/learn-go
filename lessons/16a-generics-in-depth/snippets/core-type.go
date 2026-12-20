package main

import (
	"fmt"
	"strings"
)

type Path []string

func (p Path) String() string { return "/" + strings.Join(p, "/") }

// S is "some slice type whose elements are E". Go infers S = Path from the
// argument, then E = string from S's underlying type.
func Upper[S ~[]E, E ~string](xs S) S {
	out := make(S, len(xs))
	for i, x := range xs {
		out[i] = E(strings.ToUpper(string(x)))
	}
	return out
}

func main() {
	p := Path{"usr", "local"}
	up := Upper(p)
	fmt.Printf("%v %T\n", up.String(), up)
}

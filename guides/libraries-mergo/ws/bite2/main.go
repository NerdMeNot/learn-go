package main

import (
	"fmt"

	"dario.cat/mergo"
)

type Options struct {
	Debug *bool
}

func main() {
	yes, no := true, false

	defaults := Options{Debug: &yes}
	user := Options{Debug: &no} // a pointer, so that false means "I said false"

	fmt.Println("before: user.Debug =", *user.Debug, " no =", no)
	mergo.Merge(&user, defaults)
	fmt.Println("after:  user.Debug =", *user.Debug, " no =", no)

	// WithoutDereference: a non-nil pointer is never considered empty.
	no = false
	user = Options{Debug: &no}
	mergo.Merge(&user, defaults, mergo.WithoutDereference)
	fmt.Println("with WithoutDereference: user.Debug =", *user.Debug, " no =", no)
}

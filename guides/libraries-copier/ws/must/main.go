// The "must" tag makes Copy panic when a destination field was not copied. "must,nopanic" returns an error.
package main

import (
	"fmt"

	"github.com/jinzhu/copier"
)

type Source struct {
	Name string
}

type Strict struct {
	Name  string
	Email string `copier:"must"`
}

type Gentle struct {
	Name  string
	Email string `copier:"must,nopanic"`
}

func try(label string, f func() error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-14s panic: %v\n", label, r)
		}
	}()
	fmt.Printf("%-14s error: %v\n", label, f())
}

func main() {
	src := Source{Name: "Ada"}

	try("must", func() error { return copier.Copy(&Strict{}, &src) })
	try("must,nopanic", func() error { return copier.Copy(&Gentle{}, &src) })
}

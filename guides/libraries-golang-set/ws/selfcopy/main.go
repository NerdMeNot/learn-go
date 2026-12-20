// AppendFrom copies every element of another set into this one. What if "another" is this one?
package main

import (
	"fmt"

	mapset "github.com/deckarep/golang-set/v3"
)

func main() {
	unsafe := mapset.NewThreadUnsafeSet("a", "b")
	fmt.Println("thread-unsafe set added", unsafe.AppendFrom(unsafe), "elements to itself")

	safe := mapset.NewSet("a", "b")
	fmt.Println("thread-safe set, same call...")
	fmt.Println("added", safe.AppendFrom(safe), "elements to itself")
}

// The Go way: a plain function, or a type of your own that can have methods.
package main

import (
	"fmt"
	"strings"
)

func shout(s string) string { return strings.ToUpper(s) + "!" }

type Name string

func (n Name) Shout() string { return strings.ToUpper(string(n)) + "!" }

func main() {
	fmt.Println(shout("hello"))
	fmt.Println(Name("ana").Shout())
}

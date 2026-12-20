package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	n := 3
	switch n.(type) { // n is an int, not an interface: nothing to ask
	case int:
		fmt.Println("int")
	}

	var r io.Reader = strings.NewReader("x")
	b := r.(*strings.Builder) // a Builder has no Read method: it can never be in r
	fmt.Println(b)
}

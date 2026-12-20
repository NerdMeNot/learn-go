package main

import (
	"fmt"

	"github.com/spf13/cast"
)

func main() {
	for _, in := range []any{"a b c", "a,b,c", "one", "", []any{"a", 1, true}} {
		s, err := cast.ToStringSliceE(in)
		fmt.Printf("%-30s -> %q (%d), %v\n", fmt.Sprintf("%#v", in), s, len(s), err)
	}

	n, err := cast.ToIntSliceE("1,2,3")
	fmt.Println(n, err)
	n, err = cast.ToIntSliceE("1 2 3")
	fmt.Println(n, err)
}

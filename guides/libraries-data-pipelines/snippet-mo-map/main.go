package main

import (
	"fmt"
	"strconv"

	"github.com/samber/mo"
)

func main() {
	r := mo.TupleToResult(strconv.Atoi("8080"))
	// Map's mapper must return the same type: func(int) (int, error).
	label := r.Map(func(n int) (string, error) { return "port " + strconv.Itoa(n), nil })
	fmt.Println(label.OrEmpty())
}

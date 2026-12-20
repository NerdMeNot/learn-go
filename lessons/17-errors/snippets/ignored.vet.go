package main

import (
	"fmt"
	"os"
	"strconv"
)

func add(a, b string) int {
	x, err := strconv.Atoi(a) // this err is never checked
	y, err := strconv.Atoi(b)
	if err != nil {
		return 0
	}
	return x + y
}

func main() {
	os.Remove("cache.tmp")     // error dropped: no tool here says a word
	_ = os.Remove("cache.tmp") // dropped on purpose, and visibly
	fmt.Println("sum:", add("one", "2"))
}

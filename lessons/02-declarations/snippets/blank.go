package main

import (
	"fmt"
	"strconv"
)

func main() {
	_, err := strconv.Atoi("seven") // the number is not needed, only the error
	fmt.Println("err:", err)

	for _, word := range []string{"go", "run"} { // the index is not needed
		fmt.Println("word:", word)
	}

	draft := "not used yet"
	_ = draft // keeps the build going while the code is half-written
}

package main

import (
	"fmt"
	"strings"
)

func main() {
	strings := []string{"a", "b", "c"} // a natural name for a slice of strings
	fmt.Println(strings.Join(strings, ", "))
}

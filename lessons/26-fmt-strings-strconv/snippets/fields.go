package main

import (
	"fmt"
	"strings"
)

func main() {
	typed := "  apples   3 " // someone leaned on the space bar

	fmt.Printf("%q\n", strings.Split(typed, " "))
	fmt.Printf("%q\n", strings.Fields(typed))
}

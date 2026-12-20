package main

import (
	"fmt"
	"strings"
)

func main() {
	parts := strings.Split("apples, 3", ",")
	fmt.Printf("%q\n", parts)
	fmt.Printf("%q\n", strings.TrimSpace(parts[1]))
}

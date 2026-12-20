package main

import (
	"fmt"
	"strings"
)

func main() {
	// strings has an unexported helper, indexFunc. Code outside the package cannot name it,
	// and a black-box test (package shop_test) is outside package shop in the same way.
	fmt.Println(strings.indexFunc("gopher", nil, true))
}

package main

import (
	"fmt"
	"strings"
)

func main() {
	name, price, found := strings.Cut("bread=2.25", "=")
	fmt.Printf("%q %q %v\n", name, price, found)

	name, price, found = strings.Cut("bread", "=")
	fmt.Printf("%q %q %v\n", name, price, found)
}

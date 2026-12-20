package main

import (
	"fmt"
	"os"
	"strings"
)

//nolint:all
func quiet(path string) {
	os.Remove(path)
	fmt.Println(strings.Title(path))
}

//nolint:errcheck
func careful(path string) {
	os.Remove(path)
	fmt.Println(strings.Title(path))
}

func main() {
	quiet("a.txt")
	careful("b.txt")
}

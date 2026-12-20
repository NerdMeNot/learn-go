package main

import (
	"fmt"
	"strings"
)

func main() {
	// TrimSuffix removes the string ".go" once.
	fmt.Println(strings.TrimSuffix("hello.go", ".go"))
	// TrimRight removes any of the characters '.', 'g' and 'o', as many as it finds.
	fmt.Println(strings.TrimRight("hello.go", ".go"))

	fmt.Printf("%q\n", strings.TrimSpace("  \tpadded\n"))
	fmt.Printf("%q\n", strings.Trim("--==title==--", "-="))
}

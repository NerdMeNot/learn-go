// What the size arguments allow.
package main

import (
	"fmt"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

func main() {
	id, err := gonanoid.New(0)
	fmt.Printf("New(0):               %q, %v\n", id, err)

	id, err = gonanoid.New(-1)
	fmt.Printf("New(-1):              %q, %v\n", id, err)

	id, err = gonanoid.Generate("abc", 0)
	fmt.Printf("Generate(\"abc\", 0):   %q, %v\n", id, err)

	id, err = gonanoid.New(8, 16)
	fmt.Printf("New(8, 16):           %q, %v\n", id, err)
}

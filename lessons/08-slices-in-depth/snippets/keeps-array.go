package main

import (
	"fmt"
	"slices"
)

func main() {
	data := make([]byte, 1_000_000) // say, a file read into memory
	header := data[:4]
	fmt.Println("header len:", len(header), "cap:", cap(header))

	small := slices.Clone(header) // copies 4 bytes; data can be freed
	fmt.Println("small len:", len(small), "cap:", cap(small))
}

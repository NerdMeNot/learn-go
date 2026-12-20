// Command bite1 keeps the user from each line, reading every line into one buffer.
package main

import (
	"fmt"
	"log"

	"github.com/buger/jsonparser"
)

func main() {
	lines := []string{`{"user":"ada"}`, `{"user":"bob"}`, `{"user":"cyd"}`}

	var buf []byte
	var slices [][]byte
	var copies []string
	for _, line := range lines {
		buf = append(buf[:0], line...) // the next read lands in the same memory

		slice, _, _, err := jsonparser.Get(buf, "user")
		if err != nil {
			log.Fatal(err)
		}
		slices = append(slices, slice)

		name, err := jsonparser.GetString(buf, "user")
		if err != nil {
			log.Fatal(err)
		}
		copies = append(copies, name)
	}

	fmt.Printf("kept from Get:       %s\n", slices)
	fmt.Printf("kept from GetString: %s\n", copies)
}

package main

import (
	"fmt"
	"strings"
	"testing/iotest"
)

func main() {
	// A reader that hands over one byte at a time.
	r := iotest.OneByteReader(strings.NewReader("GOPK"))

	buf := make([]byte, 4) // room for all four
	n, err := r.Read(buf)
	fmt.Printf("%d bytes: %q, error: %v\n", n, buf[:n], err)
}

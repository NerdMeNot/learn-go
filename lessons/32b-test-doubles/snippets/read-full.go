package main

import (
	"fmt"
	"io"
	"strings"
	"testing/iotest"
)

func main() {
	r := iotest.OneByteReader(strings.NewReader("GOPK"))

	buf := make([]byte, 4)
	n, err := io.ReadFull(r, buf) // keep reading until buf is full
	fmt.Printf("%d bytes: %q, error: %v\n", n, buf[:n], err)
}

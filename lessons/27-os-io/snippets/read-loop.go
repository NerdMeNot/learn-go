package main

import (
	"fmt"
	"io"
	"strings"
	"testing/iotest"
)

func main() {
	buf := make([]byte, 4)

	// DataErrReader returns the last bytes and io.EOF from the same call, as
	// the io.Reader contract allows (files and network connections may too).
	r := iotest.DataErrReader(strings.NewReader("abcdefg"))
	var got []byte
	for {
		n, err := r.Read(buf)
		if err != nil {
			break // wrong: the n bytes read in this call are dropped
		}
		got = append(got, buf[:n]...)
	}
	fmt.Printf("error first: %q\n", got)

	r = iotest.DataErrReader(strings.NewReader("abcdefg"))
	got = nil
	for {
		n, err := r.Read(buf)
		got = append(got, buf[:n]...) // use the bytes first
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("read:", err)
			break
		}
	}
	fmt.Printf("bytes first: %q\n", got)
}

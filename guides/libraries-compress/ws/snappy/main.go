package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/golang/snappy"
	"github.com/klauspost/compress/s2"
)

func main() {
	data := bytes.Repeat([]byte("hello from the other side, "), 100)

	for _, compat := range []bool{false, true} {
		var out bytes.Buffer
		var w *s2.Writer
		if compat {
			w = s2.NewWriter(&out, s2.WriterSnappyCompat())
		} else {
			w = s2.NewWriter(&out)
		}
		if _, err := w.Write(data); err != nil {
			panic(err)
		}
		if err := w.Close(); err != nil {
			panic(err)
		}

		// Somebody else's program, reading with golang/snappy.
		got, err := io.ReadAll(snappy.NewReader(&out))
		fmt.Printf("WriterSnappyCompat: %-5v  read %4d of %d bytes, error: %v\n", compat, len(got), len(data), err)
	}
}

package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/klauspost/compress/zstd"
)

func main() {
	text := strings.Repeat("the quick brown fox jumps over the lazy dog\n", 1000)

	for _, how := range []string{"nothing", "Flush", "Close"} {
		var out bytes.Buffer
		enc, err := zstd.NewWriter(&out)
		if err != nil {
			panic(err)
		}
		if _, err := io.WriteString(enc, text); err != nil {
			panic(err)
		}
		switch how {
		case "Flush":
			enc.Flush()
		case "Close":
			enc.Close()
		}
		fmt.Printf("after %-7s %2d bytes written\n", how+":", out.Len())

		dec, err := zstd.NewReader(&out)
		if err != nil {
			panic(err)
		}
		got, err := io.ReadAll(dec)
		dec.Close()
		fmt.Printf("  read back %5d of %d bytes, error: %v\n", len(got), len(text), err)
	}
}

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
)

// upper is an io.Writer that upper-cases what passes through it.
type upper struct{ w io.Writer }

func (u upper) Write(p []byte) (int, error) {
	return u.w.Write(bytes.ToUpper(p))
}

func main() {
	src := strings.NewReader("hello, reader\nand writer\n")
	hash := sha256.New()
	var saved bytes.Buffer

	// One copy, three destinations: the terminal (upper-cased), a hash, a buffer.
	n, err := io.Copy(io.MultiWriter(upper{os.Stdout}, hash, &saved), src)
	fmt.Println("copied:", n, err)
	fmt.Printf("sha256: %x...\n", hash.Sum(nil)[:6])

	first, _ := io.ReadAll(io.LimitReader(&saved, 5))
	fmt.Printf("first 5 bytes: %q\n", first)

	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	fmt.Fprint(zw, strings.Repeat("go ", 1000))
	if err := zw.Close(); err != nil { // Close writes the end of the stream
		fmt.Println(err)
		return
	}
	size := zipped.Len()
	zr, err := gzip.NewReader(&zipped)
	if err != nil {
		fmt.Println(err)
		return
	}
	plain, _ := io.ReadAll(zr)
	fmt.Println("gzip:", size, "bytes hold", len(plain))
}

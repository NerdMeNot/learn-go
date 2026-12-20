package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// note is an io.Reader with a second method, WriteTo, which makes it an
// io.WriterTo as well. io.Copy checks for that with a type assertion.
type note struct{ r *strings.Reader }

func (n note) Read(p []byte) (int, error) {
	fmt.Println("  (Read called)")
	return n.r.Read(p)
}

func (n note) WriteTo(w io.Writer) (int64, error) {
	fmt.Println("  (WriteTo called)")
	return n.r.WriteTo(w)
}

func main() {
	fmt.Println("io.Copy of a note:")
	io.Copy(os.Stdout, note{strings.NewReader("  hello\n")})

	// struct{ io.Reader } has only the Read method, so WriteTo is hidden.
	fmt.Println("io.Copy of the same note, wrapped:")
	io.Copy(os.Stdout, struct{ io.Reader }{note{strings.NewReader("  hello\n")}})
}

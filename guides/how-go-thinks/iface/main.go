package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// report needs one thing: somewhere to write. io.Writer is a one-method interface.
func report(w io.Writer, name string, n int) {
	fmt.Fprintf(w, "%s: %d\n", name, n)
}

// countingWriter never says it implements io.Writer. Having the method is enough.
type countingWriter struct{ bytes int }

func (c *countingWriter) Write(p []byte) (int, error) {
	c.bytes += len(p)
	return len(p), nil
}

func main() {
	report(os.Stdout, "terminal", 1)

	var sb strings.Builder
	report(&sb, "builder", 2)
	fmt.Print("from the builder: ", sb.String())

	var c countingWriter
	report(&c, "counter", 3)
	fmt.Println("the counter saw", c.bytes, "bytes")
}

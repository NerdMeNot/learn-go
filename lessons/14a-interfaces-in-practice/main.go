package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

// The code that needs something says what it needs: somewhere to put
// strings. The interface lives here, beside its only user.
type lineWriter interface {
	WriteString(s string) (int, error)
}

func report(w lineWriter, items []string) {
	for i, item := range items {
		w.WriteString(fmt.Sprintf("%d. %s\n", i+1, item))
	}
}

func main() {
	items := []string{"plug", "socket"}

	// Three standard library types, written long before lineWriter.
	// None of them mentions it, and each one fits.
	report(os.Stdout, items)

	var sb strings.Builder
	report(&sb, items)
	fmt.Printf("strings.Builder holds %q\n", sb.String())

	var buf bytes.Buffer
	report(&buf, items)
	fmt.Println("bytes.Buffer holds", buf.Len(), "bytes")
}

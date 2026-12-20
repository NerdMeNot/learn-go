package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// rot13 is an io.Reader that reads from another io.Reader and decodes
// ROT13 on the way through.
type rot13 struct{ src io.Reader }

func (r rot13) Read(p []byte) (int, error) {
	n, err := r.src.Read(p)
	for i, b := range p[:n] {
		switch {
		case b >= 'a' && b <= 'z':
			p[i] = 'a' + (b-'a'+13)%26
		case b >= 'A' && b <= 'Z':
			p[i] = 'A' + (b-'A'+13)%26
		}
	}
	return n, err
}

// memFile embeds *bytes.Buffer, which brings Read and Write, and adds
// Close: together that is an io.ReadWriteCloser.
type memFile struct {
	*bytes.Buffer
	closed bool
}

func (f *memFile) Close() error {
	f.closed = true
	return nil
}

func main() {
	// Any Reader into any Writer: a string, decoded, to the terminal.
	io.Copy(os.Stdout, rot13{strings.NewReader("Uryyb, tbcure\n")})

	var rwc io.ReadWriteCloser = &memFile{Buffer: new(bytes.Buffer)}
	fmt.Fprint(rwc, "kept in memory")
	data, _ := io.ReadAll(rwc)
	rwc.Close()
	fmt.Printf("read back %q, closed: %v\n", data, rwc.(*memFile).closed)
}

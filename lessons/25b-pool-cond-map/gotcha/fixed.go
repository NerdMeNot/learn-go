package main

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// greeting builds its text in a pooled buffer, and returns a copy of the bytes.
func greeting(name string) []byte {
	buf := buffers.Get().(*bytes.Buffer)
	buf.Reset()
	defer buffers.Put(buf)
	fmt.Fprintf(buf, "hello, %s", name)
	return bytes.Clone(buf.Bytes()) // a copy: the buffer goes back to the pool, the copy does not
}

func main() {
	first := greeting("ana")
	second := greeting("bo")
	fmt.Println(string(first))
	fmt.Println(string(second))
}

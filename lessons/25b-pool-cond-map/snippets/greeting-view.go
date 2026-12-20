package main

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func greeting(name string) []byte {
	buf := buffers.Get().(*bytes.Buffer)
	buf.Reset()
	defer buffers.Put(buf)
	fmt.Fprintf(buf, "hello, %s", name)
	return buf.Bytes() // the bytes still live inside buf
}

func main() {
	first := greeting("ana")
	second := greeting("bo")
	fmt.Println(string(first))
	fmt.Println(string(second))
}

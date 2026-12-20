package main

import (
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return make([]byte, 0, 1024) }}

func main() {
	b := buffers.Get().([]byte)
	b = append(b[:0], "hello"...)
	fmt.Println(string(b))
	buffers.Put(b) // a slice is three words: putting it in an any allocates
}

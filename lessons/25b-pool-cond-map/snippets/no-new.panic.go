package main

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers sync.Pool // no New function

func main() {
	buf := buffers.Get().(*bytes.Buffer) // an empty pool returns nil
	buf.WriteString("hello")
	fmt.Println(buf.String())
}

package main

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func main() {
	var logged sync.WaitGroup
	for i := range 100 {
		buf := buffers.Get().(*bytes.Buffer)
		buf.Reset()
		fmt.Fprintf(buf, "request %d", i)
		logged.Go(func() { // writes the line out later, in its own goroutine...
			_ = buf.String()
		})
		buffers.Put(buf) // ...but the buffer goes back to the pool now
	}
	logged.Wait()
	fmt.Println("done")
}

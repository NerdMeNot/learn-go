package main

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// render builds a line in a new buffer every time.
func render(id int) string {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "order %d: %s", id, "shipped")
	return buf.String()
}

// renderPooled builds it in a buffer from the pool, and puts the buffer back.
func renderPooled(id int) string {
	buf := buffers.Get().(*bytes.Buffer)
	buf.Reset()
	defer buffers.Put(buf)
	fmt.Fprintf(buf, "order %d: %s", id, "shipped")
	return buf.String() // String copies the bytes, so the buffer can be reused
}

func main() {
	fmt.Println(render(7) == renderPooled(7))
	fmt.Println("allocations per call, new buffer:   ", testing.AllocsPerRun(1000, func() { render(7) }))
	fmt.Println("allocations per call, pooled buffer:", testing.AllocsPerRun(1000, func() { renderPooled(7) }))
}

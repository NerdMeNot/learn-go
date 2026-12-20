package render

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// Render builds a line in a new buffer every time.
func Render(id int) string {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "order %d: %s", id, "shipped")
	return buf.String()
}

// RenderPooled builds it in a buffer from the pool.
func RenderPooled(id int) string {
	buf := buffers.Get().(*bytes.Buffer)
	buf.Reset()
	defer buffers.Put(buf)
	fmt.Fprintf(buf, "order %d: %s", id, "shipped")
	return buf.String()
}

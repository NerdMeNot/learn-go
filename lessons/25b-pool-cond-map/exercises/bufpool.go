package bufpool

import (
	"bytes"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// maxKept is the largest buffer worth keeping: a bigger one goes to the garbage collector.
const maxKept = 64 << 10

// getBuffer returns an empty buffer from the pool.
func getBuffer() *bytes.Buffer {
	panic("TODO: Get, assert to *bytes.Buffer, and Reset it")
}

// putBuffer gives b back to the pool, unless it has grown beyond maxKept.
func putBuffer(b *bytes.Buffer) {
	panic("TODO: check b.Cap() before Put")
}

// Join does what strings.Join does, in a pooled buffer.
func Join(parts []string, sep string) string {
	panic("TODO: getBuffer, write the parts, copy the result out, putBuffer")
}

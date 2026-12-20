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
	b := buffers.Get().(*bytes.Buffer)
	b.Reset() // whatever the last user left in it
	return b
}

// putBuffer gives b back to the pool, unless it has grown beyond maxKept.
func putBuffer(b *bytes.Buffer) {
	if b.Cap() > maxKept {
		return // one huge request must not pin a huge buffer for every later one
	}
	buffers.Put(b)
}

// Join does what strings.Join does, in a pooled buffer.
func Join(parts []string, sep string) string {
	b := getBuffer()
	defer putBuffer(b)
	for i, p := range parts {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(p)
	}
	return b.String() // a copy: the buffer can be reused once it is back in the pool
}

package count

import "io"

// CountingWriter passes every write on to the io.Writer it embeds, and
// counts the bytes that writer accepted.
type CountingWriter struct {
	io.Writer
	N int64
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	panic("TODO: write p to c.Writer, add the n it returns to c.N, return n and the error")
}

// Flush flushes the writer underneath if it has a Flush() error method,
// and does nothing (returning nil) if it has not.
func (c *CountingWriter) Flush() error {
	panic("TODO: type-assert c.Writer to interface{ Flush() error }")
}

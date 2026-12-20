package count

import "io"

// CountingWriter passes every write on to the io.Writer it embeds, and
// counts the bytes that writer accepted.
type CountingWriter struct {
	io.Writer
	N int64
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.Writer.Write(p)
	c.N += int64(n)
	return n, err
}

// Flush flushes the writer underneath if it has a Flush() error method,
// and does nothing (returning nil) if it has not.
func (c *CountingWriter) Flush() error {
	if f, ok := c.Writer.(interface{ Flush() error }); ok {
		return f.Flush()
	}
	return nil
}

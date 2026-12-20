package report

import (
	"io"
	"strconv"
)

// Tally is a concrete writer that counts bytes.
type Tally struct{ N int }

func (t *Tally) Write(p []byte) (int, error) {
	t.N += len(p)
	return len(p), nil
}

// ToWriter formats n into a local buffer and hands it to an io.Writer.
func ToWriter(w io.Writer, n int) {
	var buf [20]byte
	w.Write(strconv.AppendInt(buf[:0], int64(n), 10))
}

// ToTally does the same with the concrete type.
func ToTally(t *Tally, n int) {
	var buf [20]byte
	t.Write(strconv.AppendInt(buf[:0], int64(n), 10))
}

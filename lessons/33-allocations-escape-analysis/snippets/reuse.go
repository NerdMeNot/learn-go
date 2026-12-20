package main

import (
	"fmt"
	"io"
	"strconv"
	"testing"
)

var ids = []int{1001, 1002, 1003, 1004, 1005}

// lines makes a new string for every line.
func lines(w io.Writer) {
	for _, id := range ids {
		io.WriteString(w, "order "+strconv.Itoa(id)+"\n")
	}
}

// buffered builds every line in the same buffer.
func buffered(w io.Writer, buf []byte) []byte {
	for _, id := range ids {
		buf = buf[:0] // keep the array, forget the bytes
		buf = append(buf, "order "...)
		buf = strconv.AppendInt(buf, int64(id), 10)
		buf = append(buf, '\n')
		w.Write(buf)
	}
	return buf // hand it back, grown if it had to be
}

func main() {
	buf := make([]byte, 0, 64)
	fmt.Println("write 5 lines, allocations:")
	fmt.Println("  new string per line:", testing.AllocsPerRun(100, func() { lines(io.Discard) }))
	fmt.Println("  one reused buffer:  ", testing.AllocsPerRun(100, func() { buf = buffered(io.Discard, buf) }))
}

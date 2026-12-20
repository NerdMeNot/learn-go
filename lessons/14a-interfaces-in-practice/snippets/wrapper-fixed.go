package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
)

// shouter wraps a writer and turns everything into capitals.
type shouter struct{ io.Writer }

func (s shouter) Write(p []byte) (int, error) {
	return s.Writer.Write(bytes.ToUpper(p))
}

// Flush passes the request on to the writer inside, if it can take it.
func (s shouter) Flush() error {
	if f, ok := s.Writer.(interface{ Flush() error }); ok {
		return f.Flush()
	}
	return nil
}

// finish flushes w, if w has a Flush method.
func finish(w io.Writer) {
	f, ok := w.(interface{ Flush() error })
	fmt.Println("can flush?", ok)
	if ok {
		f.Flush()
	}
}

func main() {
	buffered := bufio.NewWriter(os.Stdout) // holds text until Flush
	w := shouter{buffered}
	fmt.Fprintln(w, "welcome back, bo")
	finish(w)
}

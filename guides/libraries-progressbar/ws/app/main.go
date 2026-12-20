// Two progress bars: one that counts items, and one that counts bytes as they
// pass through an io.Copy.
package main

import (
	"bytes"
	"io"
	"time"

	"github.com/schollz/progressbar/v3"
)

// slowReader makes a fast in-memory reader behave like a network connection.
type slowReader struct{ r io.Reader }

func (s slowReader) Read(p []byte) (int, error) {
	time.Sleep(10 * time.Millisecond)
	return s.r.Read(p)
}

func main() {
	files := []string{"a.png", "b.png", "c.png", "d.png", "e.png"}

	bar := progressbar.Default(int64(len(files)), "resizing")
	for range files {
		time.Sleep(150 * time.Millisecond) // pretend to work
		bar.Add(1)
	}

	data := bytes.Repeat([]byte("x"), 1<<20)
	bytesBar := progressbar.DefaultBytes(int64(len(data)), "uploading")
	io.Copy(io.MultiWriter(io.Discard, bytesBar), slowReader{bytes.NewReader(data)})
}

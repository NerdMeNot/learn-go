package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/wav"

	"example.com/beepdemo/tone"
)

// dropping is a reader that loses its connection after limit bytes.
type dropping struct {
	r     io.Reader
	limit int
}

func (d *dropping) Read(p []byte) (int, error) {
	if d.limit <= 0 {
		return 0, errors.New("connection reset by peer")
	}
	if len(p) > d.limit {
		p = p[:d.limit]
	}
	n, err := d.r.Read(p)
	d.limit -= n
	return n, err
}

func main() {
	s, _, err := wav.Decode(&dropping{bytes.NewReader(tone.Wav()), tone.HeaderSize + 40000})
	if err != nil {
		panic(err)
	}

	afterwards := 0
	next := beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		if afterwards >= 1000 {
			return 0, false
		}
		n := min(len(samples), 1000-afterwards)
		afterwards += n
		return n, true
	})
	playlist := beep.Seq(s, next)

	buf := make([][2]float64, 4096)
	total := 0
	for {
		n, ok := playlist.Stream(buf)
		total += n
		if !ok {
			break
		}
	}
	fmt.Println("samples streamed in total:", total)
	fmt.Println("playlist.Err():", playlist.Err())
	fmt.Println("first track's Err():", s.Err())
}

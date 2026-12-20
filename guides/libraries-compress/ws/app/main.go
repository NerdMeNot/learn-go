package main

import (
	"bytes"
	stdgzip "compress/gzip"
	"fmt"
	"io"
	"math/rand"

	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/s2"
	"github.com/klauspost/compress/zstd"
)

func main() {
	// 5,000 log lines: repetitive, but with enough changing numbers
	// that the compressor has to work.
	rng := rand.New(rand.NewSource(1))
	var text bytes.Buffer
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&text, "2026-12-18T09:%02d:%02d INFO request id=%d path=/api/items/%d status=200\n",
			i/60%60, i%60, rng.Intn(100000), rng.Intn(500))
	}
	data := text.Bytes()
	fmt.Println("original:           ", len(data), "bytes")

	// The standard library's gzip, then the same code with a new import path.
	fmt.Println("compress/gzip:      ", gzipSize(func(b *bytes.Buffer) io.WriteCloser { return stdgzip.NewWriter(b) }, data))
	fmt.Println("klauspost gzip:     ", gzipSize(func(b *bytes.Buffer) io.WriteCloser { return gzip.NewWriter(b) }, data))

	// Level 9 is the strongest the standard library has. Level 10 exists only in klauspost's.
	fmt.Println("compress/gzip, 9:   ", gzipSize(func(b *bytes.Buffer) io.WriteCloser {
		w, err := stdgzip.NewWriterLevel(b, stdgzip.BestCompression)
		if err != nil {
			panic(err)
		}
		return w
	}, data))
	fmt.Println("klauspost gzip, 9:  ", gzipSize(func(b *bytes.Buffer) io.WriteCloser {
		w, err := gzip.NewWriterLevel(b, gzip.BestCompression)
		if err != nil {
			panic(err)
		}
		return w
	}, data))
	_, err := stdgzip.NewWriterLevel(io.Discard, 10)
	fmt.Println("compress/gzip, 10:   error:", err)
	fmt.Println("klauspost gzip, 10: ", gzipSize(func(b *bytes.Buffer) io.WriteCloser {
		w, err := gzip.NewWriterLevel(b, gzip.UltraCompression)
		if err != nil {
			panic(err)
		}
		return w
	}, data))

	// zstd and s2, which the standard library doesn't have at all.
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		panic(err)
	}
	defer enc.Close()
	z := enc.EncodeAll(data, nil)
	fmt.Println("zstd:               ", len(z))
	dec, err := zstd.NewReader(nil)
	if err != nil {
		panic(err)
	}
	defer dec.Close()
	back, err := dec.DecodeAll(z, nil)
	fmt.Println("  round trip ok:    ", err == nil && bytes.Equal(back, data))

	s := s2.Encode(nil, data)
	fmt.Println("s2:                 ", len(s))
	back, err = s2.Decode(nil, s)
	fmt.Println("  round trip ok:    ", err == nil && bytes.Equal(back, data))
}

func gzipSize(newWriter func(*bytes.Buffer) io.WriteCloser, data []byte) int {
	var out bytes.Buffer
	w := newWriter(&out)
	if _, err := w.Write(data); err != nil {
		panic(err)
	}
	if err := w.Close(); err != nil {
		panic(err)
	}
	size := out.Len()
	// Prove the bytes are a real gzip stream by reading them back with the
	// standard library.
	r, err := stdgzip.NewReader(&out)
	if err != nil {
		panic(err)
	}
	back, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(back, data) {
		panic("round trip failed")
	}
	return size
}

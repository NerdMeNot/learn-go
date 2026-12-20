package main

import (
	"bytes"
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/klauspost/compress/zstd"
)

func main() {
	// A 64 MiB frame, so a decoder that stops reading early still has work waiting.
	var frame bytes.Buffer
	enc, err := zstd.NewWriter(&frame)
	if err != nil {
		panic(err)
	}
	enc.Write(make([]byte, 64<<20))
	enc.Close()

	fmt.Println("goroutines at the start:", runtime.NumGoroutine())

	for i := 0; i < 20; i++ {
		d, err := zstd.NewReader(bytes.NewReader(frame.Bytes()))
		if err != nil {
			panic(err)
		}
		io.ReadFull(d, make([]byte, 10)) // read ten bytes, walk away
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Println("after 20 decoders dropped after ten bytes:", runtime.NumGoroutine())

	for i := 0; i < 20; i++ {
		d, err := zstd.NewReader(bytes.NewReader(frame.Bytes()))
		if err != nil {
			panic(err)
		}
		io.ReadFull(d, make([]byte, 10))
		d.Close()
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Println("after 20 more, closed:                    ", runtime.NumGoroutine())
}

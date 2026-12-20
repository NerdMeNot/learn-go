package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
)

func main() {
	// 256 MiB of zeros, squeezed down. This stands in for a file somebody uploaded.
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		panic(err)
	}
	upload := enc.EncodeAll(make([]byte, 256<<20), nil)
	enc.Close()
	fmt.Println("upload size:", len(upload), "bytes")

	// A decoder with the default settings.
	dec, err := zstd.NewReader(nil)
	if err != nil {
		panic(err)
	}
	defer dec.Close()
	out, err := dec.DecodeAll(upload, nil)
	fmt.Println("default decoder, DecodeAll:  ", len(out), "bytes, error:", err)
	out = nil

	// A decoder that has been told how much it may produce.
	limited, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(1<<20))
	if err != nil {
		panic(err)
	}
	defer limited.Close()
	out, err = limited.DecodeAll(upload, nil)
	fmt.Println("limited to 1 MiB, DecodeAll: ", len(out), "bytes, error:", err)

	// The same limit on a stream: read it the way you would read an upload.
	if err := limited.Reset(bytes.NewReader(upload)); err != nil {
		panic(err)
	}
	n, err := io.Copy(io.Discard, limited)
	fmt.Println("limited to 1 MiB, streaming: ", n, "bytes, error:", err)

	// The same 256 MiB, but this time compressed as a stream instead of in one go.
	var streamed bytes.Buffer
	senc, err := zstd.NewWriter(&streamed)
	if err != nil {
		panic(err)
	}
	if _, err := senc.Write(make([]byte, 256<<20)); err != nil {
		panic(err)
	}
	if err := senc.Close(); err != nil {
		panic(err)
	}
	fmt.Println("streamed upload size:", streamed.Len(), "bytes")

	roomy, err := zstd.NewReader(bytes.NewReader(streamed.Bytes()), zstd.WithDecoderMaxMemory(64<<20))
	if err != nil {
		panic(err)
	}
	defer roomy.Close()
	n, err = io.Copy(io.Discard, roomy)
	fmt.Println("limited to 64 MiB, streaming:", n, "bytes, error:", err)

	// What does cap a stream is a limit on what you read.
	if err := roomy.Reset(bytes.NewReader(streamed.Bytes())); err != nil {
		panic(err)
	}
	n, err = io.Copy(io.Discard, io.LimitReader(roomy, 1<<20))
	fmt.Println("io.LimitReader, 1 MiB:       ", n, "bytes, error:", err)
}

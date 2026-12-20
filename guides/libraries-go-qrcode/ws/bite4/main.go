package main

import (
	"fmt"

	"github.com/yeqown/go-qrcode/writer/standard"
)

func main() {
	for _, colour := range []string{"#1a4d8f", "#fff", "navy"} {
		fmt.Printf("fg %q\n", colour)
		standard.NewWithWriter(devNull{}, standard.WithFgColorRGBHex(colour))
	}
}

type devNull struct{}

func (devNull) Write(p []byte) (int, error) { return len(p), nil }
func (devNull) Close() error                { return nil }

package main

import (
	"io"
	"os"
)

type Opener interface {
	Open() io.Reader
}

// Open returns *os.File, which is an io.Reader. That is not enough:
// the result type must be exactly io.Reader.
type Config struct{ Path string }

func (c Config) Open() *os.File {
	f, _ := os.Open(c.Path)
	return f
}

var _ Opener = Config{}

func main() {}

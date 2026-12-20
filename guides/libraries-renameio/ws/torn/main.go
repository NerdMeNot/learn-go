package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/google/renameio/v2"
)

const size = 1 << 20

// trial rewrites one file again and again while another goroutine keeps
// reading it. A read is "torn" if it is neither the full old file nor the
// full new one.
func trial(name string, write func(path string, data []byte, perm os.FileMode) error) {
	dir, err := os.MkdirTemp("", "torn")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "data")

	a := bytes.Repeat([]byte("a"), size)
	b := bytes.Repeat([]byte("b"), size)
	if err := write(path, a, 0o644); err != nil {
		panic(err)
	}

	var stop atomic.Bool
	var reads, torn, missing int
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !stop.Load() {
			got, err := os.ReadFile(path)
			reads++
			switch {
			case err != nil:
				missing++
			case !bytes.Equal(got, a) && !bytes.Equal(got, b):
				torn++
			}
		}
	}()

	for i := 0; i < 200; i++ {
		next := a
		if i%2 == 0 {
			next = b
		}
		if err := write(path, next, 0o644); err != nil {
			panic(err)
		}
	}
	stop.Store(true)
	wg.Wait()
	fmt.Printf("%-18s torn reads: %v, failed reads: %v\n", name, torn > 0, missing > 0)
}

func main() {
	trial("os.WriteFile", os.WriteFile)
	trial("renameio.WriteFile", func(path string, data []byte, perm os.FileMode) error {
		return renameio.WriteFile(path, data, perm)
	})
}

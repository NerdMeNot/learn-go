package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/blevesearch/bleve/v2"
)

func main() {
	dir, err := os.MkdirTemp("", "lock")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "help.bleve")

	index, err := bleve.New(path, bleve.NewIndexMapping())
	if err != nil {
		panic(err)
	}
	defer index.Close()
	fmt.Println("index is open")

	// Opening a second copy of an index that's already open.
	done := make(chan error, 1)
	go func() {
		_, err := bleve.Open(path)
		done <- err
	}()
	select {
	case err := <-done:
		fmt.Println("second Open returned:", err)
	case <-time.After(3 * time.Second):
		fmt.Println("second Open: still waiting after 3 seconds")
	}

	// The same thing, but with a limit on how long to wait for the lock.
	start := time.Now()
	_, err = bleve.OpenUsing(path, map[string]interface{}{"bolt_timeout": "1s"})
	fmt.Printf("with bolt_timeout 1s: %v (after about %d s)\n", err, int(time.Since(start).Round(time.Second)/time.Second))
}

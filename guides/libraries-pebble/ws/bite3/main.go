package main

import (
	"fmt"
	"log"
	"os"

	"github.com/cockroachdb/pebble/v2"
)

func main() {
	dir, err := os.MkdirTemp("", "locked-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	first, err := pebble.Open(dir, &pebble.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer first.Close()

	// A second Open of the same directory, say from another handler or
	// another process.
	second, err := pebble.Open(dir, &pebble.Options{})
	fmt.Println("second open error:", err)
	if err == nil {
		second.Close()
	}
}

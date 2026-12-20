// Two Opens of the same file, the second with a timeout so it can say no.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
)

func main() {
	dir, err := os.MkdirTemp("", "lock")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "app.db")

	first, err := bolt.Open(path, 0o600, nil)
	if err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	_, err = bolt.Open(path, 0o600, &bolt.Options{Timeout: 500 * time.Millisecond})
	fmt.Printf("second open while the first is alive: %v (waited about %s)\n", err, time.Since(start).Round(100*time.Millisecond))

	first.Close()
	second, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 500 * time.Millisecond})
	fmt.Printf("second open after the first is closed: %v\n", err)
	second.Close()
}

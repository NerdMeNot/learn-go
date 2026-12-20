// Reuse one buffer for every Put in a transaction, then read the values back.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

func main() {
	dir, err := os.MkdirTemp("", "buffer")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	db, err := bolt.Open(filepath.Join(dir, "app.db"), 0o600, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	names := []string{"ada", "grace", "edsger"}
	buf := make([]byte, 0, 16)
	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket([]byte("people"))
		if err != nil {
			return err
		}
		for i, name := range names {
			buf = append(buf[:0], name...) // reuse the same memory each time round
			if err := b.Put(fmt.Appendf(nil, "id-%d", i), buf); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	err = db.View(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte("people")).ForEach(func(k, v []byte) error {
			fmt.Printf("%s = %s\n", k, v)
			return nil
		})
	})
	if err != nil {
		log.Fatal(err)
	}
}

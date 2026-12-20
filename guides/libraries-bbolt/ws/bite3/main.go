// Fill a database, delete everything, and look at the file size. Then compact into a new file.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

func size(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		log.Fatal(err)
	}
	return fmt.Sprintf("%d KB", info.Size()/1024)
}

func main() {
	dir, err := os.MkdirTemp("", "shrink")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "app.db")
	db, err := bolt.Open(path, 0o600, nil)
	if err != nil {
		log.Fatal(err)
	}

	value := make([]byte, 1024)
	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucket([]byte("b"))
		return err
	}); err != nil {
		log.Fatal(err)
	}
	for batch := 0; batch < 20; batch++ {
		err = db.Update(func(tx *bolt.Tx) error {
			b := tx.Bucket([]byte("b"))
			for i := 0; i < 1000; i++ {
				if err := b.Put(fmt.Appendf(nil, "key-%02d-%04d", batch, i), value); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("20,000 values of 1 KB:", size(path))

	err = db.Update(func(tx *bolt.Tx) error {
		return tx.DeleteBucket([]byte("b"))
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("after deleting all of them:", size(path))

	// Compact copies what is live into a fresh file.
	smaller, err := bolt.Open(filepath.Join(dir, "compact.db"), 0o600, nil)
	if err != nil {
		log.Fatal(err)
	}
	if err := bolt.Compact(smaller, db, 65536); err != nil {
		log.Fatal(err)
	}
	smaller.Close()
	db.Close()
	fmt.Println("compacted copy:", size(filepath.Join(dir, "compact.db")))
}

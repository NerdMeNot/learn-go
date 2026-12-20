// A visit counter that survives restarts: one file, one bucket, big-endian numbers as values.
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"time"

	bolt "go.etcd.io/bbolt"
)

func main() {
	// The Timeout matters: without it, Open waits forever if another process has the file.
	db, err := bolt.Open("visits.db", 0o600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Update is one read-write transaction. Everything inside it lands together, or not at all.
	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte("visits"))
		if err != nil {
			return err
		}
		for _, page := range []string{"/", "/about", "/"} {
			n := uint64(0)
			if v := b.Get([]byte(page)); v != nil {
				n = binary.BigEndian.Uint64(v)
			}
			next := binary.BigEndian.AppendUint64(nil, n+1)
			if err := b.Put([]byte(page), next); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// View is a read-only transaction. Keys come back in byte order.
	err = db.View(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte("visits")).ForEach(func(k, v []byte) error {
			fmt.Printf("%-7s %d\n", k, binary.BigEndian.Uint64(v))
			return nil
		})
	})
	if err != nil {
		log.Fatal(err)
	}
}
